// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package acctest_test

// Acceptance tests against the OTE sandbox (https://ote.hitechcloud.vn/api).
// OTE simulates every write, so ordering and paying here bills nothing.
//
//	TF_ACC=1 HITECHCLOUD_TOKEN=<OTE token> go test ./internal/acctest/ -run TestAccOTE -v
//
// The services used below exist on the public OTE demo account
// (demo@ote.hitechcloud.vn); override them with HITECHCLOUD_ACC_* variables
// when running with another OTE account.

import (
	"fmt"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/acctest"
)

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

var (
	accVPS     = env("HITECHCLOUD_ACC_VPS_ID", "700000258")
	accStorage = env("HITECHCLOUD_ACC_STORAGE_ID", "700000260")
	accProduct = env("HITECHCLOUD_ACC_PRODUCT_ID", "3028")
)

func TestAccOTE_readOnly(t *testing.T) {
	acctest.PreCheckOTE(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheckOTE(t) },
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: acctest.OTEProvider + fmt.Sprintf(`
data "hitechcloud_services" "all" {}
data "hitechcloud_domains" "all" {}
data "hitechcloud_invoices" "all" {}
data "hitechcloud_service" "vps" {
  service_id = %[1]q
}
data "hitechcloud_service_methods" "vps" {
  service_id = %[1]q
}
data "hitechcloud_server_power" "vps" {
  service_id = %[1]q
}
data "hitechcloud_s3_credentials" "s3" {
  service_id = %[2]q
}
data "hitechcloud_order_quote" "q" {
  product_id = %[3]q
  cycle      = "m"
}
data "hitechcloud_product_groups" "all" {}
`, accVPS, accStorage, accProduct),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.hitechcloud_services.all", "services.#"),
				resource.TestCheckResourceAttrSet("data.hitechcloud_domains.all", "domains.#"),
				resource.TestCheckResourceAttrSet("data.hitechcloud_invoices.all", "invoices.#"),
				resource.TestCheckResourceAttr("data.hitechcloud_service.vps", "service_id", accVPS),
				resource.TestCheckResourceAttrSet("data.hitechcloud_service.vps", "status"),
				resource.TestCheckResourceAttr("data.hitechcloud_service_methods.vps", "power_driver", "htcpve"),
				resource.TestCheckResourceAttrSet("data.hitechcloud_server_power.vps", "power_state"),
				resource.TestCheckResourceAttrSet("data.hitechcloud_s3_credentials.s3", "access_key"),
				resource.TestCheckResourceAttrSet("data.hitechcloud_order_quote.q", "total"),
				resource.TestCheckResourceAttr("data.hitechcloud_product_groups.all", "groups.#", "9"),
			),
		}},
	})
}

// Orders a product (simulated), pays it from the OTE balance, relabels it and
// cancels it on destroy.
func TestAccOTE_cloudServerOrder(t *testing.T) {
	acctest.PreCheckOTE(t)
	cfg := func(label string) string {
		return acctest.OTEProvider + fmt.Sprintf(`
resource "hitechcloud_cloud_server" "test" {
  product_id       = %q
  cycle            = "m"
  label            = %q
  pay_with_balance = true
  cancel_reason    = "terraform acceptance test"
}
`, accProduct, label)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheckOTE(t) },
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: cfg("tf-acc-1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("hitechcloud_cloud_server.test", "id"),
					resource.TestCheckResourceAttrSet("hitechcloud_cloud_server.test", "invoice_id"),
					resource.TestCheckResourceAttr("hitechcloud_cloud_server.test", "invoice_paid", "true"),
					resource.TestCheckResourceAttr("hitechcloud_cloud_server.test", "label", "tf-acc-1"),
				),
			},
			{
				Config: cfg("tf-acc-2"),
				Check:  resource.TestCheckResourceAttr("hitechcloud_cloud_server.test", "label", "tf-acc-2"),
			},
			{
				ResourceName:      "hitechcloud_cloud_server.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"product_id", "cycle", "custom", "pay_with_balance", "wait_for_active",
					"active_timeout", "cancel_immediately", "cancel_reason", "order_number", "invoice_id", "invoice_paid",
					"domain", "promocode", "pay_method", "label"},
			},
		},
	})
}

// Registers a domain (simulated) and changes nameservers / lock / auto-renew.
func TestAccOTE_domain(t *testing.T) {
	acctest.PreCheckOTE(t)
	name := fmt.Sprintf("tf-acc-%d.com", rand.IntN(1_000_000_000))
	cfg := func(ns2 string, lock bool) string {
		return acctest.OTEProvider + fmt.Sprintf(`
resource "hitechcloud_domain" "test" {
  name             = %q
  nameservers      = ["ns5.hitechcloud.vn", %q]
  registrar_lock   = %t
  autorenew        = true
  pay_with_balance = true
}
`, name, ns2, lock)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheckOTE(t) },
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: cfg("ns6.hitechcloud.vn", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("hitechcloud_domain.test", "id"),
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "registrar_lock", "true"),
				),
			},
			{
				Config: cfg("ns7.hitechcloud.vn", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "nameservers.1", "ns7.hitechcloud.vn"),
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "registrar_lock", "false"),
				),
			},
		},
	})
}

// Reads the S3 key of an existing storage service through import (no rotation).
func TestAccOTE_s3AccessKeyImport(t *testing.T) {
	acctest.PreCheckOTE(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheckOTE(t) },
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: acctest.OTEProvider + fmt.Sprintf(`
resource "hitechcloud_s3_access_key" "test" {
  service_id = %q
}
`, accStorage),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("hitechcloud_s3_access_key.test", "access_key"),
				resource.TestCheckResourceAttrSet("hitechcloud_s3_access_key.test", "secret_key"),
			),
		}},
	})
}

func TestCheckOTEEnvRefusesProduction(t *testing.T) {
	t.Setenv("HITECHCLOUD_TOKEN", "x")
	t.Setenv("HITECHCLOUD_API_URL", "https://api.hitechcloud.vn/api")
	if err := acctest.CheckOTEEnv(); err == nil {
		t.Fatal("production base URL accepted for acceptance tests")
	}
	t.Setenv("HITECHCLOUD_API_URL", "https://ote.hitechcloud.vn/api")
	if err := acctest.CheckOTEEnv(); err != nil {
		t.Fatalf("OTE refused: %v", err)
	}
	t.Setenv("HITECHCLOUD_API_URL", "")
	t.Setenv("HITECHCLOUD_ENDPOINT", "https://evil.example/api")
	if err := acctest.CheckOTEEnv(); err == nil {
		t.Fatal("foreign endpoint accepted")
	}
}
