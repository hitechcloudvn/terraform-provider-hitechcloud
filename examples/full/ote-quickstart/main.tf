# End-to-end walkthrough against the OTE sandbox (nothing is billed).
#   export HITECHCLOUD_OTE=true
#   export HITECHCLOUD_USERNAME="demo@ote.hitechcloud.vn"   # public OTE demo account
#   export HITECHCLOUD_PASSWORD="<OTE demo password, see README>"
#   terraform init && terraform apply
terraform {
  required_providers {
    hitechcloud = {
      source  = "hitechcloudvn/hitechcloud"
      version = "~> 1.3"
    }
  }
}

provider "hitechcloud" {
  ote = true
}

data "hitechcloud_order_quote" "vps" {
  product_id = "3028"
  cycle      = "m"
}

resource "hitechcloud_cloud_server" "demo" {
  product_id       = "3028"
  cycle            = "m"
  label            = "terraform-ote"
  pay_with_balance = true # OTE: the sandbox invoice is marked paid and the service becomes Active
}

resource "hitechcloud_domain" "demo" {
  name             = "terraform-ote-demo-123.com"
  nameservers      = ["ns5.hitechcloud.vn", "ns6.hitechcloud.vn"]
  registrar_lock   = true
  autorenew        = false
  pay_with_balance = true
}

output "quote_total" {
  value = data.hitechcloud_order_quote.vps.total
}

output "server_status" {
  value = hitechcloud_cloud_server.demo.status
}
