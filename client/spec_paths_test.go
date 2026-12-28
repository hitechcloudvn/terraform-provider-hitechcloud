// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// rawPassthrough lists methods that take the API path from the caller; they
// are transport helpers, not endpoints of their own.
var rawPassthrough = map[string]bool{
	"Get": true, "Post": true, "Put": true, "Delete": true, "DoJSON": true, "GetRaw": true,
}

var specPlaceholder = regexp.MustCompile(`@[A-Za-z_]+|\{[^}]+\}`)

// loadSpecIndex returns METHOD + " " + regexp for every operation of the
// User API spec committed in spec/openapi.json.
func loadSpecIndex(t *testing.T) map[string][]*regexp.Regexp {
	t.Helper()
	raw, err := os.ReadFile("../spec/openapi.json")
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	var spec struct {
		BasePath string                                `json:"basePath"`
		Paths    map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse spec: %v", err)
	}
	base := strings.TrimRight(spec.BasePath, "/")
	idx := map[string][]*regexp.Regexp{}
	for p, ops := range spec.Paths {
		p = "/" + strings.TrimLeft(p, "/")
		if base != "" && !strings.HasPrefix(p, base+"/") {
			p = base + p
		}
		parts := strings.Split(p, "/")
		for i, s := range parts {
			if specPlaceholder.MatchString(s) {
				parts[i] = "[^/]+"
			} else {
				parts[i] = regexp.QuoteMeta(s)
			}
		}
		rx := regexp.MustCompile("^" + strings.Join(parts, "/") + "/?$")
		for m := range ops {
			switch m {
			case "get", "post", "put", "delete", "patch":
				idx[strings.ToUpper(m)] = append(idx[strings.ToUpper(m)], rx)
			}
		}
	}
	return idx
}

// dummyArg builds an argument value for a client method parameter.
func dummyArg(t reflect.Type) reflect.Value {
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	if t == ctxType {
		return reflect.ValueOf(context.Background())
	}
	switch t.Kind() {
	case reflect.String:
		return reflect.ValueOf("1").Convert(t)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return reflect.ValueOf(1).Convert(t)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return reflect.ValueOf(uint(1)).Convert(t)
	case reflect.Float32, reflect.Float64:
		return reflect.ValueOf(1.0).Convert(t)
	case reflect.Bool:
		return reflect.ValueOf(true)
	case reflect.Map:
		return reflect.MakeMap(t)
	case reflect.Slice:
		return reflect.MakeSlice(t, 0, 0)
	case reflect.Pointer:
		return reflect.New(t.Elem())
	case reflect.Struct:
		v := reflect.New(t).Elem()
		for i := 0; i < t.NumField(); i++ {
			if f := v.Field(i); f.CanSet() && f.Kind() == reflect.String {
				f.SetString("1")
			}
		}
		return v
	}
	return reflect.Zero(t)
}

// TestClientPathsExistInSpec calls every exported Client method against a
// mock server and fails when a request uses a method+path that is not part of
// the User API spec (spec/openapi.json). Methods that refuse locally with
// ErrEndpointNotAvailable send no request and therefore pass.
func TestClientPathsExistInSpec(t *testing.T) {
	idx := loadSpecIndex(t)
	var mu sync.Mutex
	seen := map[string][]string{} // "METHOD /path" -> client methods
	var current string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		k := r.Method + " " + r.URL.Path
		seen[k] = append(seen[k], current)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	cli, err := New(Config{Endpoint: srv.URL, Token: "t", Timeout: 2 * time.Second, MaxRetries: 0,
		RetryWaitMin: time.Millisecond, RetryWaitMax: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	v := reflect.ValueOf(cli)
	typ := v.Type()
	calls := 0
	for i := 0; i < typ.NumMethod(); i++ {
		m := typ.Method(i)
		if rawPassthrough[m.Name] {
			continue
		}
		mt := m.Type
		if mt.NumIn() < 2 || mt.In(1) != reflect.TypeOf((*context.Context)(nil)).Elem() {
			continue // not an API call
		}
		args := []reflect.Value{v}
		for j := 1; j < mt.NumIn(); j++ {
			if mt.IsVariadic() && j == mt.NumIn()-1 {
				break
			}
			args = append(args, dummyArg(mt.In(j)))
		}
		mu.Lock()
		current = m.Name
		mu.Unlock()
		func() {
			defer func() { _ = recover() }()
			m.Func.Call(args)
		}()
		calls++
	}

	var bad []string
	for k, who := range seen {
		parts := strings.SplitN(k, " ", 2)
		ok := false
		for _, rx := range idx[parts[0]] {
			if rx.MatchString(parts[1]) {
				ok = true
				break
			}
		}
		if !ok {
			bad = append(bad, k+" <- "+strings.Join(who, ","))
		}
	}
	sort.Strings(bad)
	t.Logf("%d client methods called, %d distinct requests", calls, len(seen))
	if len(bad) > 0 {
		t.Fatalf("%d requests are not in spec/openapi.json:\n  %s", len(bad), strings.Join(bad, "\n  "))
	}
}

// TestRemappedAndUnavailableEndpoints pins the v1.4.0 route fixes.
func TestRemappedAndUnavailableEndpoints(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	cli := newTestClient(t, srv)
	ctx := context.Background()

	_, _ = cli.SyncDomain(ctx, "7")
	_, _ = cli.GetBandwidthGraphs(ctx, "7")
	_, _ = cli.ListAvailableVMIPs(ctx, "7", "9", "0")
	_, _ = cli.GetVMUsageGraph(ctx, "7", "9", "cpu")
	want := []string{
		"POST /api/domain/7/sync?",
		"GET /api/service/7/bandwidth?",
		"GET /api/service/7/vms/9/ips?iface=0",
		"GET /api/service/7/vms/9/usage/cpu?",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("requests:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	got = nil
	checks := []error{}
	_, err := cli.GetPBSConnectionInfo(ctx, "7")
	checks = append(checks, err)
	_, err = cli.GetVMRDNS(ctx, "7", "9")
	checks = append(checks, err)
	checks = append(checks, cli.SetVMRDNS(ctx, "7", "9", "1.2.3.4", "a.example"))
	checks = append(checks, cli.ChangeVMHostname(ctx, "7", "9", "h"))
	_, err = cli.GetVMUsageGraph(ctx, "7", "9", "disk")
	checks = append(checks, err)
	_, err = cli.GetEmailMFAStatus(ctx, "client", "1")
	checks = append(checks, err)
	for i, err := range checks {
		if !errors.Is(err, ErrEndpointNotAvailable) {
			t.Errorf("check %d: err = %v, want ErrEndpointNotAvailable", i, err)
		}
	}
	if len(got) != 0 {
		t.Fatalf("unavailable methods sent requests: %v", got)
	}
}
