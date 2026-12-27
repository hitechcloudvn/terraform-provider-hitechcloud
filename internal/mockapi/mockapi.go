// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

// Package mockapi is an in-memory, stateful imitation of the slice of the
// HiTechCloud User API used by the order/domain/storage resources. It mirrors
// the response shapes observed on the OTE sandbox and backs the provider's
// unit tests (no network, no Terraform credentials).
package mockapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
)

// Server is the mock API.
type Server struct {
	*httptest.Server

	mu       sync.Mutex
	next     int
	Services map[string]map[string]any
	Invoices map[string]map[string]any
	Domains  map[string]map[string]any
	Records  map[string][]map[string]any // "service/zone" -> records
	Power    map[string]string
	S3Secret map[string]string
	// Calls records "METHOD /path" of every request (body in Bodies).
	Calls  []string
	Bodies []map[string]any
}

// New starts a mock server.
func New() *Server {
	s := &Server{
		next:     700000000,
		Services: map[string]map[string]any{},
		Invoices: map[string]map[string]any{},
		Domains:  map[string]map[string]any{},
		Records:  map[string][]map[string]any{},
		Power:    map[string]string{},
		S3Secret: map[string]string{},
	}
	s.Server = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

// Called reports whether "METHOD /path" was requested.
func (s *Server) Called(call string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.Calls {
		if c == call {
			return true
		}
	}
	return false
}

// BodyOf returns the JSON body of the last "METHOD /path" request.
func (s *Server) BodyOf(call string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.Calls) - 1; i >= 0; i-- {
		if s.Calls[i] == call {
			return s.Bodies[i]
		}
	}
	return nil
}

func (s *Server) id() string {
	s.next++
	return fmt.Sprint(s.next)
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

var (
	reService = regexp.MustCompile(`^/api/service/(\d+)(/.*)?$`)
	reDomain  = regexp.MustCompile(`^/api/domain/(\d+)(/.*)?$`)
	reOrder   = regexp.MustCompile(`^/api/order/(\d+)$`)
	reInvoice = regexp.MustCompile(`^/api/invoice/(\d+)(/credit)?$`)
	reCert    = regexp.MustCompile(`^/api/certificate/(\d+)$`)
)

func methodsFor(product string) []any {
	routes := []string{"GET /service/@id/label", "POST /service/@id/label", "POST /service/@id/cancel",
		"GET /service/@id/cycle", "POST /service/@id/cycle"}
	switch product {
	case "3028": // cloud server (Proxmox module)
		routes = append(routes, "GET /service/@id/htcpve/status", "POST /service/@id/htcpve/power",
			"GET /service/@id/htcpve/snapshots", "POST /service/@id/htcpve/snapshots", "POST /service/@id/reinstall")
	case "2345": // dedicated
		routes = append(routes, "POST /service/@id/poweron", "POST /service/@id/poweroff", "GET /service/@id/status")
	case "4100": // storage
		routes = append(routes, "GET /service/@id/s3", "GET /service/@id/s3/credentials", "POST /service/@id/s3/key")
	case "700": // licence
		routes = append(routes, "GET /service/@id/licensing/details")
	}
	out := []any{}
	for _, r := range routes {
		parts := strings.SplitN(r, " ", 2)
		out = append(out, map[string]any{"name": r, "method": parts[0], "route": parts[1]})
	}
	return out
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	body := map[string]any{}
	if r.Method != http.MethodGet {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	p := r.URL.Path
	s.Calls = append(s.Calls, r.Method+" "+p)
	s.Bodies = append(s.Bodies, body)

	switch {
	case p == "/api/login":
		write(w, 200, map[string]any{"token": "jwt-test", "refresh": "refresh-test"})
		return
	case p == "/api/details":
		write(w, 200, map[string]any{"client": map[string]any{"id": "22127", "email": "demo@ote.hitechcloud.vn"}})
		return
	case p == "/api/service" && r.Method == http.MethodGet:
		list := []any{}
		for _, svc := range s.Services {
			list = append(list, svc)
		}
		write(w, 200, map[string]any{"services": list})
		return
	case p == "/api/quote":
		write(w, 200, map[string]any{"items": map[string]any{"0": map[string]any{"valid": true, "name": "Demo", "total": "199000.00"}},
			"summary": map[string]any{"total": "199000.00"}})
		return
	case p == "/api/domain/lookup":
		write(w, 200, map[string]any{"success": true, "name": body["name"], "available": true, "premium": false,
			"periods": []any{map[string]any{"id": 9101, "period": 1, "register": "300000"}}})
		return
	case p == "/api/domain/order":
		id := s.id()
		ns := []any{"ns5.hitechcloud.vn", "ns6.hitechcloud.vn"}
		if v, ok := body["nameservers"].([]any); ok && len(v) > 0 {
			ns = v
		}
		inv := s.id()
		s.Invoices[inv] = map[string]any{"id": inv, "status": "Unpaid", "total": "300000.00", "domain": id}
		s.Domains[id] = map[string]any{"id": id, "name": body["name"], "status": "Pending Registration", "expires": "2027-12-27",
			"ns": ns, "reglock": false, "autorenew": "1"}
		write(w, 200, map[string]any{"order_num": 111, "invoice_id": inv, "items": []any{
			map[string]any{"type": "Domain Register", "id": id, "name": body["name"], "status": "Pending Registration"}}})
		return
	case strings.HasPrefix(p, "/api/domain/name/"):
		name := strings.TrimPrefix(p, "/api/domain/name/")
		for _, d := range s.Domains {
			if d["name"] == name {
				write(w, 200, map[string]any{"details": d})
				return
			}
		}
		write(w, 404, map[string]any{"error": []any{"item_not_found"}})
		return
	case p == "/api/certificate/order":
		id := s.id()
		s.Services[id] = map[string]any{"id": id, "name": "SSL", "status": "Pending", "domain": "www.example.vn"}
		write(w, 200, map[string]any{"order_num": 222, "invoice_id": s.id(), "items": []any{map[string]any{"id": id}}})
		return
	}

	if m := reOrder.FindStringSubmatch(p); m != nil && r.Method == http.MethodPost {
		id, inv := s.id(), s.id()
		cycle, _ := body["cycle"].(string)
		dom, _ := body["domain"].(string)
		s.Services[id] = map[string]any{"id": id, "product_id": m[1], "name": "Demo product #" + m[1], "status": "Pending",
			"billingcycle": cycle, "domain": dom, "category": "OTE", "category_url": "cloud-vds", "label": "", "next_due": "2027-01-27", "total": "199000.00"}
		s.Invoices[inv] = map[string]any{"id": inv, "status": "Unpaid", "total": "199000.00", "service": id,
			"items": []any{map[string]any{"type": "Service", "description": "Demo"}}}
		s.Power[id] = "running"
		write(w, 200, map[string]any{"order_num": 333, "invoice_id": inv, "items": []any{
			map[string]any{"type": "Hosting", "id": id, "product_id": m[1], "status": "Pending"}}})
		return
	}
	if m := reInvoice.FindStringSubmatch(p); m != nil {
		inv, ok := s.Invoices[m[1]]
		if !ok {
			write(w, 404, map[string]any{"error": []any{"invoice_not_found"}})
			return
		}
		if m[2] == "/credit" {
			inv["status"] = "Paid"
			if sid, ok := inv["service"].(string); ok {
				s.Services[sid]["status"] = "Active"
			}
			if did, ok := inv["domain"].(string); ok {
				s.Domains[did]["status"] = "Active"
			}
			write(w, 200, map[string]any{"success": true, "invoice_id": m[1]})
			return
		}
		write(w, 200, map[string]any{"invoice": inv})
		return
	}
	if m := reCert.FindStringSubmatch(p); m != nil {
		svc, ok := s.Services[m[1]]
		if !ok {
			write(w, 404, map[string]any{"error": []any{"not_found"}})
			return
		}
		write(w, 200, map[string]any{"certificate": svc})
		return
	}
	if m := reDomain.FindStringSubmatch(p); m != nil {
		d, ok := s.Domains[m[1]]
		if !ok {
			write(w, 404, map[string]any{"error": []any{"item_not_found"}})
			return
		}
		switch m[2] {
		case "":
			write(w, 200, map[string]any{"details": d})
		case "/ns":
			if r.Method == http.MethodPut {
				d["ns"] = body["nameservers"]
				write(w, 200, map[string]any{"success": true})
				return
			}
			write(w, 200, map[string]any{"success": true, "nameservers": d["ns"]})
		case "/reglock":
			if r.Method == http.MethodPut {
				d["reglock"] = body["switch"]
				write(w, 200, map[string]any{"success": true})
				return
			}
			write(w, 200, map[string]any{"success": true, "registrar_lock": d["reglock"]})
		case "/autorenew":
			if r.Method == http.MethodPut {
				if b, _ := body["autorenew"].(bool); b {
					d["autorenew"] = "1"
				} else {
					d["autorenew"] = "0"
				}
				write(w, 200, map[string]any{"success": true})
				return
			}
			write(w, 200, map[string]any{"success": true, "autorenew": d["autorenew"]})
		case "/idprotection":
			d["idprotection"] = body["switch"]
			write(w, 200, map[string]any{"success": true})
		default:
			write(w, 501, map[string]any{"error": []any{"ote_not_simulated"}})
		}
		return
	}
	if m := reService.FindStringSubmatch(p); m != nil {
		id, sub := m[1], m[2]
		svc, ok := s.Services[id]
		if !ok {
			write(w, 404, map[string]any{"error": []any{"service_not_found"}})
			return
		}
		product, _ := svc["product_id"].(string)
		switch {
		case sub == "":
			write(w, 200, map[string]any{"service": svc})
		case sub == "/methods":
			write(w, 200, map[string]any{"methods": methodsFor(product)})
		case sub == "/label" && r.Method == http.MethodPost:
			svc["label"] = body["label"]
			write(w, 200, map[string]any{"success": true, "info": []any{"label_updated"}})
		case sub == "/label":
			write(w, 200, map[string]any{"label": svc["label"]})
		case sub == "/cycle" && r.Method == http.MethodPost:
			svc["billingcycle"] = body["cycle"]
			write(w, 200, map[string]any{"success": true})
		case sub == "/cancel":
			svc["cancel_requested"] = body["immediate"]
			write(w, 200, map[string]any{"success": true, "info": []any{"cancell_sent"}})
		case sub == "/htcpve/power":
			if body["action"] == "start" {
				s.Power[id] = "running"
			} else {
				s.Power[id] = "stopped"
			}
			write(w, 200, map[string]any{"success": true, "action": body["action"]})
		case sub == "/htcpve/status":
			write(w, 200, map[string]any{"success": true, "status": map[string]any{"power": s.Power[id], "vmid": 100}})
		case sub == "/poweron" || sub == "/poweroff":
			s.Power[id] = map[string]string{"/poweron": "running", "/poweroff": "stopped"}[sub]
			write(w, 200, map[string]any{"success": true})
		case sub == "/status":
			st := "on"
			if s.Power[id] == "stopped" {
				st = "off"
			}
			write(w, 200, map[string]any{"status": st})
		case sub == "/reinstall":
			svc["reinstalled_with"] = body["profile"]
			write(w, 200, map[string]any{"success": true})
		case sub == "/s3":
			write(w, 200, map[string]any{"success": true, "endpoint": "https://s3.example", "region": "hn01", "path_style": true})
		case sub == "/s3/credentials":
			if s.S3Secret[id] == "" {
				s.S3Secret[id] = "secret-0"
			}
			write(w, 200, map[string]any{"success": true, "access_key": "AK" + id, "secret_key": s.S3Secret[id], "endpoint": "https://s3.example"})
		case sub == "/s3/key":
			s.S3Secret[id] = "secret-" + s.id()
			write(w, 200, map[string]any{"success": true})
		case sub == "/licensing/details":
			write(w, 200, map[string]any{"license_key": "LIC-" + id, "status": "Active", "ip": "203.0.113.10"})
		case sub == "/cloudns/zones":
			write(w, 200, map[string]any{"zones": []any{map[string]any{"name": "example.vn"}}})
		case strings.HasPrefix(sub, "/cloudns/zone/"):
			s.cloudns(w, r, id, strings.TrimPrefix(sub, "/cloudns/zone/"), body)
		default:
			write(w, 501, map[string]any{"error": []any{"ote_not_simulated"}})
		}
		return
	}
	write(w, 404, map[string]any{"error": []any{"not_found"}})
}

func (s *Server) cloudns(w http.ResponseWriter, r *http.Request, svc, rest string, body map[string]any) {
	parts := strings.Split(rest, "/")
	zone := parts[0]
	key := svc + "/" + zone
	switch {
	case len(parts) == 2 && parts[1] == "records":
		write(w, 200, map[string]any{"records": s.Records[key]})
	case len(parts) == 2 && parts[1] == "record" && r.Method == http.MethodPost:
		rec := map[string]any{"id": s.id(), "type": body["type"], "name": body["name"], "content": body["content"], "ttl": body["ttl"], "priority": body["priority"]}
		s.Records[key] = append(s.Records[key], rec)
		write(w, 200, map[string]any{"success": true, "id": rec["id"]})
	case len(parts) == 3 && parts[1] == "record":
		recs := s.Records[key]
		for i, rec := range recs {
			if rec["id"] != parts[2] {
				continue
			}
			if r.Method == http.MethodDelete {
				s.Records[key] = append(recs[:i], recs[i+1:]...)
			} else {
				for _, k := range []string{"type", "name", "content", "ttl", "priority"} {
					if v, ok := body[k]; ok {
						rec[k] = v
					}
				}
			}
			write(w, 200, map[string]any{"success": true})
			return
		}
		write(w, 404, map[string]any{"error": []any{"record_not_found"}})
	default:
		write(w, 404, map[string]any{"error": []any{"not_found"}})
	}
}
