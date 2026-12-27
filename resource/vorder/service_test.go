// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vorder_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/acctest"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/mockapi"
)

var orderTimeAttrs = []string{"product_id", "cycle", "domain", "custom", "promocode", "pay_method", "pay_with_balance",
	"wait_for_active", "active_timeout", "label", "cancel_immediately", "cancel_reason", "order_number", "invoice_id",
	"invoice_paid", "power_state", "reinstall_template", "reinstall_root_password", "reinstall_trigger"}

// cancelled checks (on the pre-destroy state) that destroy sent a cancellation request.
func cancelled(mock *mockapi.Server, addr string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[addr]
		if !ok {
			return fmt.Errorf("%s not found in state", addr)
		}
		if !mock.Called("POST /api/service/" + rs.Primary.ID + "/cancel") {
			return fmt.Errorf("no cancellation request was sent for service %s", rs.Primary.ID)
		}
		if body := mock.BodyOf("POST /api/service/" + rs.Primary.ID + "/cancel"); body["immediate"] != false {
			return fmt.Errorf("cancel body = %v, want immediate=false", body)
		}
		return nil
	}
}

func TestMockService_lifecycle(t *testing.T) {
	mock := mockapi.New()
	defer mock.Close()

	cfg := func(label, cycle string) string {
		return acctest.MockProvider(mock.URL) + fmt.Sprintf(`
resource "hitechcloud_service" "test" {
  product_id       = "1234"
  cycle            = %q
  label            = %q
  custom           = { "1" = "a" }
  pay_with_balance = true
}
`, cycle, label)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		CheckDestroy:             cancelled(mock, "hitechcloud_service.test"),
		Steps: []resource.TestStep{
			{
				Config: cfg("first", "m"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("hitechcloud_service.test", "id"),
					resource.TestCheckResourceAttr("hitechcloud_service.test", "status", "Active"),
					resource.TestCheckResourceAttr("hitechcloud_service.test", "invoice_paid", "true"),
					resource.TestCheckResourceAttr("hitechcloud_service.test", "label", "first"),
					resource.TestCheckResourceAttr("hitechcloud_service.test", "order_number", "333"),
					func(*terraform.State) error {
						body := mock.BodyOf("POST /api/order/1234")
						if body["cycle"] != "m" || body["custom"] == nil {
							return fmt.Errorf("order body = %v", body)
						}
						return nil
					},
				),
			},
			{
				Config: cfg("second", "q"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("hitechcloud_service.test", "label", "second"),
					resource.TestCheckResourceAttr("hitechcloud_service.test", "billing_cycle", "q"),
				),
			},
			{
				ResourceName:            "hitechcloud_service.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: orderTimeAttrs,
			},
		},
	})
}

func TestMockCloudServer_power(t *testing.T) {
	mock := mockapi.New()
	defer mock.Close()
	cfg := func(state string) string {
		return acctest.MockProvider(mock.URL) + fmt.Sprintf(`
resource "hitechcloud_cloud_server" "test" {
  product_id         = "3028"
  cycle              = "m"
  power_state        = %q
  reinstall_template = "ubuntu-24.04"
  reinstall_trigger  = "1"
}
`, state)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: cfg("stopped"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("hitechcloud_cloud_server.test", "power_state", "stopped"),
					resource.TestCheckResourceAttr("hitechcloud_cloud_server.test", "power_driver", "htcpve"),
					resource.TestCheckResourceAttr("hitechcloud_cloud_server.test", "status", "Pending"),
					resource.TestCheckResourceAttr("hitechcloud_cloud_server.test", "invoice_paid", "false"),
				),
			},
			{
				Config: cfg("running"),
				Check:  resource.TestCheckResourceAttr("hitechcloud_cloud_server.test", "power_state", "running"),
			},
			{
				Config: `` + acctest.MockProvider(mock.URL) + `
resource "hitechcloud_cloud_server" "test" {
  product_id         = "3028"
  cycle              = "m"
  power_state        = "running"
  reinstall_template = "ubuntu-24.04"
  reinstall_trigger  = "2"
}
`,
				Check: func(*terraform.State) error {
					for _, svc := range mock.Services {
						if svc["reinstalled_with"] == "ubuntu-24.04" {
							return nil
						}
					}
					return fmt.Errorf("reinstall was not requested")
				},
			},
		},
	})
	if mock.Called("POST /api/invoice/700000002/credit") {
		t.Fatal("invoice paid although pay_with_balance is false")
	}
}

func TestMockDedicatedStorageLicense(t *testing.T) {
	mock := mockapi.New()
	defer mock.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: acctest.MockProvider(mock.URL) + `
resource "hitechcloud_dedicated_server" "d" {
  product_id  = "2345"
  power_state = "stopped"
}
resource "hitechcloud_storage_service" "s" {
  product_id = "4100"
}
resource "hitechcloud_license" "l" {
  product_id = "700"
}
resource "hitechcloud_hosting" "h" {
  product_id = "500"
  domain     = "example.vn"
}
resource "hitechcloud_gpu_server" "g" {
  product_id = "3201"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("hitechcloud_dedicated_server.d", "power_driver", "basic"),
				resource.TestCheckResourceAttr("hitechcloud_dedicated_server.d", "power_state", "stopped"),
				resource.TestCheckResourceAttr("hitechcloud_storage_service.s", "s3_endpoint", "https://s3.example"),
				resource.TestCheckResourceAttr("hitechcloud_storage_service.s", "s3_path_style", "true"),
				resource.TestCheckResourceAttrSet("hitechcloud_license.l", "license_key"),
				resource.TestCheckResourceAttr("hitechcloud_license.l", "license_details.status", "Active"),
				resource.TestCheckResourceAttr("hitechcloud_hosting.h", "domain", "example.vn"),
				resource.TestCheckResourceAttr("hitechcloud_gpu_server.g", "power_driver", ""),
			),
		}},
	})
}
