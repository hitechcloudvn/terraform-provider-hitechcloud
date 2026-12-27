// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vdomain_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/acctest"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/mockapi"
)

func TestMockDomain_lifecycle(t *testing.T) {
	mock := mockapi.New()
	defer mock.Close()
	cfg := func(ns2 string, lock bool) string {
		return acctest.MockProvider(mock.URL) + fmt.Sprintf(`
resource "hitechcloud_domain" "test" {
  name             = "terraform-test.vn"
  nameservers      = ["ns5.hitechcloud.vn", %q]
  registrar_lock   = %t
  autorenew        = true
  id_protection    = true
  pay_with_balance = true
}
`, ns2, lock)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			id := s.RootModule().Resources["hitechcloud_domain.test"].Primary.ID
			if mock.Domains[id]["autorenew"] != "0" {
				return fmt.Errorf("destroy did not turn auto-renew off")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: cfg("ns6.hitechcloud.vn", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "status", "Active"),
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "tld_id", "9101"),
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "registrar_lock", "true"),
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "autorenew", "true"),
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "invoice_paid", "true"),
					func(*terraform.State) error {
						b := mock.BodyOf("POST /api/domain/order")
						if b["action"] != "register" || b["tld_id"] != "9101" {
							return fmt.Errorf("order body = %v", b)
						}
						return nil
					},
				),
			},
			{
				Config: cfg("ns7.hitechcloud.vn", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "nameservers.1", "ns7.hitechcloud.vn"),
					resource.TestCheckResourceAttr("hitechcloud_domain.test", "registrar_lock", "false"),
				),
			},
			{
				ResourceName:            "hitechcloud_domain.test",
				ImportState:             true,
				ImportStateId:           "terraform-test.vn",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action", "years", "pay_with_balance", "id_protection", "order_number", "invoice_id", "invoice_paid", "tld_id"},
			},
		},
	})
}
