<p align="center"><img src="presentation/images/banner-en.png" alt="Terraform Provider for HiTechCloud: Describe servers, domains, DNS and storage of HiTechCloud in Terraform files"></p>

# Terraform Provider for HiTechCloud

**English** · [Tiếng Việt](README.vi.md)

Terraform provider for the HiTechCloud User API, version 1.4.0, with 47 resources and 61 data sources: cloud, dedicated and GPU servers, domains, DNS, S3 storage, SSL certificates, billing and support. It suits teams that keep infrastructure in Git. You need Terraform 1.0 or newer and a personal access token; a public OTE sandbox lets you try everything without cost.

**Showcase**: [features, flow, components](presentation/SHOWCASE.md) · **Overview deck**: [PowerPoint](presentation/terraform-provider-hitechcloud-en.pptx), [PDF](presentation/terraform-provider-hitechcloud-en.pdf)

<p align="center"><img src="presentation/images/features-en.png" alt="What you can manage: Servers; Domains and DNS; S3 storage; AI Factory; Billing data; Import"></p>

## How it works

<p align="center"><img src="presentation/images/flow-en.png" alt="Write → Plan → Apply → Destroy"></p>

## Requirements

[![CI](https://github.com/hitechcloudvn/terraform-provider-hitechcloud/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/terraform-provider-hitechcloud/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/License-MPL--2.0-blue.svg)](LICENSE)

- Terraform 1.0 or newer (plugin protocol 6)
- A HiTechCloud account and a personal access token, or the public OTE demo account
- Go 1.26 or newer, only to build from source

Source address: `hitechcloudvn/hitechcloud`. The provider is built with the [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework).

## Installation

The provider is **not on the Terraform Registry / OpenTofu Registry yet**, so
`terraform init` cannot download `hitechcloudvn/hitechcloud` by itself. Install
it from a [GitHub release](https://github.com/hitechcloudvn/terraform-provider-hitechcloud/releases)
(zips for linux/darwin amd64+arm64 and windows/amd64, with `SHA256SUMS` and a
GPG signature) in one of two ways.

**Filesystem mirror (recommended; works with `terraform init` and lock files).**

```sh
VERSION=1.4.0
OS_ARCH=linux_amd64   # darwin_arm64, darwin_amd64, linux_arm64, windows_amd64
BASE=https://github.com/hitechcloudvn/terraform-provider-hitechcloud/releases/download/v$VERSION
DIR=~/.terraform.d/plugins/registry.terraform.io/hitechcloudvn/hitechcloud/$VERSION/$OS_ARCH
curl -fLO "$BASE/terraform-provider-hitechcloud_${VERSION}_${OS_ARCH}.zip"
curl -fLO "$BASE/terraform-provider-hitechcloud_${VERSION}_SHA256SUMS"
sha256sum --ignore-missing -c "terraform-provider-hitechcloud_${VERSION}_SHA256SUMS"
mkdir -p "$DIR" && unzip -o "terraform-provider-hitechcloud_${VERSION}_${OS_ARCH}.zip" -d "$DIR"
```

`~/.terraform.d/plugins` is an implicit mirror, so the usual
`source = "hitechcloudvn/hitechcloud"` now resolves locally. To keep other
providers coming from the registry while forcing this one to the mirror, add to
`~/.terraformrc` (`%APPDATA%/terraform.rc` on Windows):

```hcl
provider_installation {
  filesystem_mirror {
    path    = "/home/you/.terraform.d/plugins"
    include = ["registry.terraform.io/hitechcloudvn/*"]
  }
  direct {
    exclude = ["registry.terraform.io/hitechcloudvn/*"]
  }
}
```

OpenTofu uses the same layout under `registry.opentofu.org/hitechcloudvn/hitechcloud`.

**Development override (quick local testing, skips `terraform init`).**
Unzip the binary anywhere (or `make build`) and point Terraform at the folder:

```hcl
provider_installation {
  dev_overrides {
    "hitechcloudvn/hitechcloud" = "/path/to/folder/with/terraform-provider-hitechcloud"
  }
  direct {}
}
```

Once the provider is published on the registries, plain `terraform init` will
work and neither block is needed.

## Authentication

The provider uses the public HiTechCloud **User API** through the official Go
SDK ([`hitechcloud-sdk/sdk/go/v2`](https://github.com/hitechcloudvn/hitechcloud-sdk)):
JSON request bodies, retry on HTTP 429 (honouring `Retry-After`) and on
transient errors of read requests, one automatic token refresh on 401.

The recommended credential is a **personal access token** (`hbuat_...`) created
on my.hitechcloud.vn:

```sh
export HITECHCLOUD_TOKEN="hbuat_..."
```

`username`/`password` (`HITECHCLOUD_USERNAME`/`HITECHCLOUD_PASSWORD`) and a
session `token` + `refresh_token` (`HITECHCLOUD_REFRESH_TOKEN`) are still
accepted. Never hard-code credentials in Terraform configuration.

## Provider configuration

```terraform
terraform {
  required_providers {
    hitechcloud = {
      source  = "hitechcloudvn/hitechcloud"
      version = "~> 1.4"
    }
  }
}

provider "hitechcloud" {
  # token           = "hbuat_..."  # or HITECHCLOUD_TOKEN
  # base_url        = "production" # or HITECHCLOUD_API_URL; "ote" or any URL (/api is appended)
  # ote             = true         # or HITECHCLOUD_OTE=true -> https://ote.hitechcloud.vn/api
  # max_retries     = 3            # or HITECHCLOUD_MAX_RETRIES (0 disables retries)
  # request_timeout = "60s"        # or HITECHCLOUD_REQUEST_TIMEOUT
  # endpoint        = "..."        # deprecated alias of base_url (HITECHCLOUD_ENDPOINT)
}
```

## OTE sandbox

`ote = true` points the provider at `https://ote.hitechcloud.vn/api`, which
accepts every write (orders, payments, domain registrations, power actions)
with a consistent simulated state and **bills nothing**. A public demo account
exists for trying the provider: `demo@ote.hitechcloud.vn` / `ote-demo-2026`.
See [`examples/full/ote-quickstart`](examples/full/ote-quickstart).

## Money

Ordering resources (`hitechcloud_service`, `hitechcloud_cloud_server`,
`hitechcloud_dedicated_server`, `hitechcloud_gpu_server`,
`hitechcloud_storage_service`, `hitechcloud_hosting`, `hitechcloud_license`,
`hitechcloud_domain`, `hitechcloud_ssl_certificate`) create **real orders and
invoices** on production. `pay_with_balance = true` pays the invoice from the
account credit right away; otherwise the invoice waits for payment on
my.hitechcloud.vn. The User API cannot delete a service or a domain:
`terraform destroy` sends a **cancellation request** (domains: turns auto-renew
off) and says so in a warning. Nothing is refunded automatically.

## Usage example

```terraform
resource "hitechcloud_dns_zone" "example" {
  service_id = "1"
  name       = "example.com"
}

resource "hitechcloud_dns_record" "www" {
  service_id = "1"
  zone_id    = hitechcloud_dns_zone.example.zone_id
  name       = "www"
  type       = "A"
  content    = "203.0.113.10"
  ttl        = 3600
}
```

## Resources

Every name links to its page with arguments, attributes and import format.

| Area | Names (prefix `hitechcloud_`) |
|---|---|
| Orders | [`service`](docs/resources/service.md), [`cloud_server`](docs/resources/cloud_server.md), [`dedicated_server`](docs/resources/dedicated_server.md), [`gpu_server`](docs/resources/gpu_server.md), [`storage_service`](docs/resources/storage_service.md), [`hosting`](docs/resources/hosting.md), [`license`](docs/resources/license.md), [`domain`](docs/resources/domain.md), [`ssl_certificate`](docs/resources/ssl_certificate.md) |
| Service settings | [`service_label`](docs/resources/service_label.md), [`service_billing_cycle`](docs/resources/service_billing_cycle.md), [`service_autorenew`](docs/resources/service_autorenew.md), [`service_ip`](docs/resources/service_ip.md), [`rdns`](docs/resources/rdns.md), [`ipam_rdns`](docs/resources/ipam_rdns.md) |
| Virtual machines | [`vm`](docs/resources/vm.md), [`vm_interface`](docs/resources/vm_interface.md), [`vm_firewall_rule`](docs/resources/vm_firewall_rule.md), [`vm_snapshot`](docs/resources/vm_snapshot.md), [`pve_snapshot`](docs/resources/pve_snapshot.md), [`pve_backup`](docs/resources/pve_backup.md), [`pve_rdns`](docs/resources/pve_rdns.md) |
| Domains | [`domain_settings`](docs/resources/domain_settings.md), [`domain_contact_info`](docs/resources/domain_contact_info.md), [`domain_dns_record`](docs/resources/domain_dns_record.md), [`domain_forwarding`](docs/resources/domain_forwarding.md), [`email_forwarding`](docs/resources/email_forwarding.md), [`dnssec_key`](docs/resources/dnssec_key.md) |
| DNS | [`dns_zone`](docs/resources/dns_zone.md), [`dns_record`](docs/resources/dns_record.md), [`cloudns_record`](docs/resources/cloudns_record.md) |
| S3 storage | [`s3_bucket`](docs/resources/s3_bucket.md), [`s3_access_key`](docs/resources/s3_access_key.md), [`s3_subuser`](docs/resources/s3_subuser.md) |
| AI Factory | [`ai_instance`](docs/resources/ai_instance.md), [`ai_ssh_key`](docs/resources/ai_ssh_key.md), [`ai_volume`](docs/resources/ai_volume.md), [`ai_template`](docs/resources/ai_template.md), [`ai_cluster`](docs/resources/ai_cluster.md) |
| Account and partners | [`contact`](docs/resources/contact.md), [`ticket`](docs/resources/ticket.md), [`url_shortener_link`](docs/resources/url_shortener_link.md), [`pmg_domain`](docs/resources/pmg_domain.md), [`partner_lead`](docs/resources/partner_lead.md), [`partner_payout`](docs/resources/partner_payout.md), [`affiliate_adv_voucher`](docs/resources/affiliate_adv_voucher.md) |
| Deprecated | [`vm_rdns`](docs/resources/vm_rdns.md) |

`vm_rdns` is deprecated: the User API has no reverse DNS per VM; use `rdns`. A contact can be created and updated but not deleted, and destroying a ticket closes it.

## Data sources

| Area | Names (prefix `hitechcloud_`) |
|---|---|
| Catalogue and prices | [`categories`](docs/data-sources/categories.md), [`subcategories`](docs/data-sources/subcategories.md), [`products`](docs/data-sources/products.md), [`product`](docs/data-sources/product.md), [`product_config`](docs/data-sources/product_config.md), [`product_groups`](docs/data-sources/product_groups.md), [`order_quote`](docs/data-sources/order_quote.md), [`server_stock`](docs/data-sources/server_stock.md), [`ssl_products`](docs/data-sources/ssl_products.md) |
| Services | [`services`](docs/data-sources/services.md), [`service`](docs/data-sources/service.md), [`group_services`](docs/data-sources/group_services.md), [`service_methods`](docs/data-sources/service_methods.md), [`service_resources`](docs/data-sources/service_resources.md), [`server_power`](docs/data-sources/server_power.md), [`willexpired`](docs/data-sources/willexpired.md), [`statuses`](docs/data-sources/statuses.md), [`license`](docs/data-sources/license.md) |
| Billing and account | [`account`](docs/data-sources/account.md), [`balance`](docs/data-sources/balance.md), [`invoices`](docs/data-sources/invoices.md), [`invoice`](docs/data-sources/invoice.md), [`payment_methods`](docs/data-sources/payment_methods.md), [`payment_fees`](docs/data-sources/payment_fees.md), [`account_logs`](docs/data-sources/account_logs.md), [`contacts`](docs/data-sources/contacts.md), [`notifications`](docs/data-sources/notifications.md), [`locations`](docs/data-sources/locations.md), [`partner`](docs/data-sources/partner.md), [`affiliate`](docs/data-sources/affiliate.md), [`affiliate_adv`](docs/data-sources/affiliate_adv.md) |
| Domains and DNS | [`domains`](docs/data-sources/domains.md), [`domain`](docs/data-sources/domain.md), [`domain_tlds`](docs/data-sources/domain_tlds.md), [`domain_availability`](docs/data-sources/domain_availability.md), [`domain_contact`](docs/data-sources/domain_contact.md), [`domain_dns_types`](docs/data-sources/domain_dns_types.md), [`dnssec_keys`](docs/data-sources/dnssec_keys.md), [`dns_zones`](docs/data-sources/dns_zones.md), [`cloudns_zones`](docs/data-sources/cloudns_zones.md), [`cloudns_records`](docs/data-sources/cloudns_records.md), [`whois`](docs/data-sources/whois.md) |
| Servers and network | [`vms`](docs/data-sources/vms.md), [`pve`](docs/data-sources/pve.md), [`ipam`](docs/data-sources/ipam.md) |
| Storage and certificates | [`s3_buckets`](docs/data-sources/s3_buckets.md), [`s3_connection`](docs/data-sources/s3_connection.md), [`s3_credentials`](docs/data-sources/s3_credentials.md), [`s3_subusers`](docs/data-sources/s3_subusers.md), [`certificates`](docs/data-sources/certificates.md), [`certificate`](docs/data-sources/certificate.md) |
| AI Factory | [`ai_instance_types`](docs/data-sources/ai_instance_types.md), [`ai_cluster_types`](docs/data-sources/ai_cluster_types.md), [`ai_ssh_keys`](docs/data-sources/ai_ssh_keys.md), [`ai_volumes`](docs/data-sources/ai_volumes.md) |
| Support and portal | [`tickets`](docs/data-sources/tickets.md), [`ticket_departments`](docs/data-sources/ticket_departments.md), [`news`](docs/data-sources/news.md), [`url_shortener_links`](docs/data-sources/url_shortener_links.md) |
| Deprecated | [`pbs`](docs/data-sources/pbs.md), [`mfa_status`](docs/data-sources/mfa_status.md) |

`pbs` and `mfa_status` are deprecated: their routes are not in the User API and a read fails with a clear error.

## Importing existing resources

Resources support `terraform import` with composite IDs:

```sh
terraform import hitechcloud_dns_zone.example service_id/zone_id
terraform import hitechcloud_dns_record.www service_id/zone_id/record_id
terraform import hitechcloud_vm.web service_id/vm_id
terraform import hitechcloud_ai_instance.gpu service_id/instance_id
terraform import hitechcloud_s3_bucket.photos service_id/bucket_name
```

See the resource documentation in the [provider documentation](docs/index.md) for the exact import ID
format of every resource.

## Building from source

```sh
git clone https://github.com/hitechcloudvn/terraform-provider-hitechcloud.git
cd terraform-provider-hitechcloud
make build        # build for the current platform
make install      # install into ~/.terraform.d/plugins for local use
```

## Testing

```sh
make test      # unit tests + resource tests against an in-memory mock API (needs terraform on PATH)
make testacc   # acceptance tests, OTE sandbox ONLY (TF_ACC=1, HITECHCLOUD_TOKEN for OTE)
make docs      # regenerate docs/ with tfplugindocs
```

Acceptance tests live in `internal/acctest` and refuse to run against any host
other than `ote.hitechcloud.vn`. In CI they run when the repository has the
`HITECHCLOUD_OTE_TOKEN` or `HITECHCLOUD_OTE_USERNAME`/`HITECHCLOUD_OTE_PASSWORD`
secrets (one login per run).

## Releases and signing

A `v*` tag starts `.github/workflows/release.yml`. [GoReleaser](https://goreleaser.com) builds ZIP files for linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 and windows/amd64 with `terraform-registry-manifest.json` (protocol 6.0).

Every release ships `SHA256SUMS` plus a detached GPG signature
(`SHA256SUMS.sig`). The ASCII-armored public signing key (fingerprint
`1CA3844693B18FA2FEABBC622F780BEC94499FD2`) is **not** committed to this
repository; it is kept in the secret store only. See
[`docs/guides/release-signing.md`](docs/guides/release-signing.md) for how to
verify releases and how to configure the `GPG_PRIVATE_KEY` / `GPG_PASSPHRASE`
(or `PASSPHRASE`) repository secrets for your own signing key. Without
`GPG_PRIVATE_KEY` the release workflow publishes unsigned archives, which the
Terraform Registry does not accept.

## License

Mozilla Public License 2.0. See [LICENSE](LICENSE).

## Project documents

[License](LICENSE) · [Security policy](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md) · [Changelog](CHANGELOG.md)
