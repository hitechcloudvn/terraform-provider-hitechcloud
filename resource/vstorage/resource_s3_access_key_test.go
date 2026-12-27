// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vstorage_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/acctest"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/internal/mockapi"
)

func TestMockS3AccessKey_rotation(t *testing.T) {
	mock := mockapi.New()
	defer mock.Close()
	cfg := func(trigger string) string {
		return acctest.MockProvider(mock.URL) + `
resource "hitechcloud_storage_service" "s" {
  product_id = "4100"
}
resource "hitechcloud_s3_access_key" "k" {
  service_id       = hitechcloud_storage_service.s.id
  rotation_trigger = "` + trigger + `"
}
data "hitechcloud_s3_credentials" "c" {
  service_id = hitechcloud_s3_access_key.k.service_id
}
`
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: cfg("a"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("hitechcloud_s3_access_key.k", "secret_key", "secret-0"),
					resource.TestCheckResourceAttrPair("hitechcloud_s3_access_key.k", "access_key", "data.hitechcloud_s3_credentials.c", "access_key"),
				),
			},
			{
				Config: cfg("b"),
				Check:  resource.TestCheckResourceAttrWith("hitechcloud_s3_access_key.k", "secret_key", notEqual("secret-0")),
			},
			{
				ResourceName:            "hitechcloud_s3_access_key.k",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"rotation_trigger"},
			},
		},
	})
}

func notEqual(old string) resource.CheckResourceAttrWithFunc {
	return func(v string) error {
		if v == old {
			return errSame
		}
		return nil
	}
}

type sameErr struct{}

func (sameErr) Error() string { return "secret was not rotated" }

var errSame = sameErr{}
