// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vdns_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/acctest"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/mockapi"
)

func TestMockCloudnsRecord(t *testing.T) {
	mock := mockapi.New()
	defer mock.Close()
	cfg := func(content string) string {
		return acctest.MockProvider(mock.URL) + `
resource "hitechcloud_service" "dns" {
  product_id = "800"
}
resource "hitechcloud_cloudns_record" "a" {
  service_id = hitechcloud_service.dns.id
  zone       = "example.vn"
  type       = "A"
  name       = "www"
  content    = "` + content + `"
}
data "hitechcloud_cloudns_zones" "z" {
  service_id = hitechcloud_service.dns.id
}
data "hitechcloud_cloudns_records" "r" {
  service_id = hitechcloud_service.dns.id
  zone       = "example.vn"
  depends_on = [hitechcloud_cloudns_record.a]
}
`
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: cfg("203.0.113.10"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("hitechcloud_cloudns_record.a", "record_id"),
					resource.TestCheckResourceAttr("data.hitechcloud_cloudns_zones.z", "zones.0", "example.vn"),
					resource.TestCheckResourceAttr("data.hitechcloud_cloudns_records.r", "records.#", "1"),
				),
			},
			{
				Config: cfg("203.0.113.11"),
				Check:  resource.TestCheckResourceAttr("hitechcloud_cloudns_record.a", "content", "203.0.113.11"),
			},
			{
				ResourceName:      "hitechcloud_cloudns_record.a",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
