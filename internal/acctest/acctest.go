// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

// Package acctest holds the helpers shared by the provider tests.
//
// Two kinds of tests exist:
//
//   - Mock tests (resource.UnitTest) run on every `go test` against the
//     in-memory API of internal/mockapi.
//   - Acceptance tests (resource.Test, TF_ACC=1) run ONLY against the OTE
//     sandbox. PreCheckOTE refuses any other host, and the generated provider
//     block always sets `ote = true`, so an acceptance run can never place a
//     real order on production.
package acctest

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/provider"
)

// ProviderFactories returns the protocol 6 factories for resource.TestCase.
func ProviderFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"hitechcloud": providerserver.NewProtocol6WithError(provider.New("test")()),
	}
}

// MockProvider returns a provider block pointed at a mock server.
func MockProvider(url string) string {
	return `
provider "hitechcloud" {
  base_url    = "` + url + `"
  token       = "hbuat_test"
  max_retries = 0
}
`
}

// OTEProvider is the provider block of every acceptance test.
const OTEProvider = `
provider "hitechcloud" {
  ote = true
}
`

// CheckOTEEnv returns an error unless the environment can only reach OTE.
func CheckOTEEnv() error {
	for _, env := range []string{provider.EnvBaseURL, provider.EnvEndpoint} {
		if v := os.Getenv(env); v != "" && !client.IsOTE(v) {
			return fmt.Errorf("%s=%q is not the OTE sandbox: acceptance tests never run against production", env, v)
		}
	}
	if os.Getenv(provider.EnvToken) == "" && (os.Getenv(provider.EnvUsername) == "" || os.Getenv(provider.EnvPassword) == "") {
		return fmt.Errorf("set %s (OTE token) or %s/%s (OTE account)", provider.EnvToken, provider.EnvUsername, provider.EnvPassword)
	}
	return nil
}

// PreCheckOTE skips unless TF_ACC is set and fails when the run could reach
// anything but the OTE sandbox.
func PreCheckOTE(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests run only with TF_ACC=1 (against the OTE sandbox)")
	}
	if err := CheckOTEEnv(); err != nil {
		t.Fatal(err)
	}
	// Belt and braces: force the OTE preset for the provider process too.
	t.Setenv(provider.EnvOTE, "true")
}
