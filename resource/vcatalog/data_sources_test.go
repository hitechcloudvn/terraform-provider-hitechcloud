// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vcatalog_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/acctest"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/mockapi"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vcatalog"
)

func TestGroupsCatalogue(t *testing.T) {
	groups := vcatalog.Groups()
	if len(groups) != 9 {
		t.Fatalf("groups = %d, want 9", len(groups))
	}
	for _, g := range groups {
		if len(g.Products) == 0 {
			t.Errorf("group %s has no products", g.Key)
		}
	}
}

func TestMockCatalogDataSources(t *testing.T) {
	mock := mockapi.New()
	defer mock.Close()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: acctest.MockProvider(mock.URL) + `
resource "hitechcloud_cloud_server" "vps" {
  product_id       = "3028"
  pay_with_balance = true
}
data "hitechcloud_invoice" "inv" {
  id = hitechcloud_cloud_server.vps.invoice_id
}
data "hitechcloud_order_quote" "q" {
  product_id = "3028"
  cycle      = "m"
}
data "hitechcloud_product_groups" "compute" {
  group = "compute"
}
data "hitechcloud_group_services" "compute" {
  group      = "compute"
  depends_on = [hitechcloud_cloud_server.vps]
}
data "hitechcloud_service_methods" "m" {
  service_id = hitechcloud_cloud_server.vps.id
}
data "hitechcloud_server_power" "p" {
  service_id = hitechcloud_cloud_server.vps.id
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.hitechcloud_invoice.inv", "status", "Paid"),
				resource.TestCheckResourceAttr("data.hitechcloud_invoice.inv", "items.0", "Demo"),
				resource.TestCheckResourceAttr("data.hitechcloud_order_quote.q", "total", "199000.00"),
				resource.TestCheckResourceAttr("data.hitechcloud_order_quote.q", "valid", "true"),
				resource.TestCheckResourceAttr("data.hitechcloud_product_groups.compute", "groups.0.key", "compute"),
				resource.TestCheckResourceAttr("data.hitechcloud_group_services.compute", "services.#", "1"),
				resource.TestCheckResourceAttr("data.hitechcloud_service_methods.m", "power_driver", "htcpve"),
				resource.TestCheckResourceAttr("data.hitechcloud_service_methods.m", "reinstall", "true"),
				resource.TestCheckResourceAttr("data.hitechcloud_server_power.p", "power_state", "running"),
			),
		}},
	})
}
