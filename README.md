# Terraform Provider for HiTechCloud

This is the official [Terraform](https://www.terraform.io) provider for the
[HiTechCloud](https://hitechcloud.vn) platform. It is built on the
[Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework)
and covers the HiTechCloud User API: compute (VMs), AI Factory (GPU instances,
volumes, templates, clusters), DNS, domains, S3 storage, billing, account and
portal utilities.

- **Source address:** `hitechcloudvn/hitechcloud`
- **Registry namespace:** `registry.terraform.io/hitechcloudvn/hitechcloud`
- **Protocol:** Terraform Plugin Protocol 6

## Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.26 (for building from source)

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

## Provider Configuration

```terraform
terraform {
  required_providers {
    hitechcloud = {
      source  = "hitechcloudvn/hitechcloud"
      version = "~> 1.3"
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

### OTE sandbox

`ote = true` points the provider at `https://ote.hitechcloud.vn/api`, which
accepts every write (orders, payments, domain registrations, power actions)
with a consistent simulated state and **bills nothing**. A public demo account
exists for trying the provider: `demo@ote.hitechcloud.vn` / `ote-demo-2026`.
See [`examples/full/ote-quickstart`](examples/full/ote-quickstart).

### Money

Ordering resources (`hitechcloud_service`, `hitechcloud_cloud_server`,
`hitechcloud_dedicated_server`, `hitechcloud_gpu_server`,
`hitechcloud_storage_service`, `hitechcloud_hosting`, `hitechcloud_license`,
`hitechcloud_domain`, `hitechcloud_ssl_certificate`) create **real orders and
invoices** on production. `pay_with_balance = true` pays the invoice from the
account credit right away; otherwise the invoice waits for payment on
my.hitechcloud.vn. The User API cannot delete a service or a domain:
`terraform destroy` sends a **cancellation request** (domains: turns auto-renew
off) and says so in a warning. Nothing is refunded automatically.

## Usage Example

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

| Resource | Description |
| --- | --- |
| `hitechcloud_service` | Order any product (generic), label, billing cycle, cancel on destroy |
| `hitechcloud_cloud_server` | Order a Cloud Server / VPS / VDS, power state, OS reinstall |
| `hitechcloud_dedicated_server` | Order a dedicated server, power state, reinstall |
| `hitechcloud_gpu_server` | Order a GPU server, power state |
| `hitechcloud_storage_service` | Order S3 object storage (exposes endpoint/region) |
| `hitechcloud_hosting` | Order web / email hosting for a domain |
| `hitechcloud_license` | Order a software licence (exposes licence key/details) |
| `hitechcloud_domain` | Register or transfer a domain, nameservers, registrar lock, auto-renew |
| `hitechcloud_ssl_certificate` | Order an SSL certificate |
| `hitechcloud_s3_access_key` | S3 access/secret key of a storage service, rotation |
| `hitechcloud_pve_snapshot` | Snapshot of a Proxmox cloud server |
| `hitechcloud_cloudns_record` | Record in a managed DNS (ClouDNS) zone |
| `hitechcloud_dns_zone` | DNS zone of a hosted service |
| `hitechcloud_dns_record` | Record inside a DNS zone |
| `hitechcloud_domain_dns_record` | DNS record of a registered domain |
| `hitechcloud_domain_settings` | Domain nameservers / autorenew / registrar lock / ID protection |
| `hitechcloud_vm` | Virtual machine |
| `hitechcloud_vm_interface` | Network interface of a VM |
| `hitechcloud_vm_firewall_rule` | VM firewall rule |
| `hitechcloud_service_ip` | Additional IP of a service |
| `hitechcloud_ai_instance` | AI Factory GPU instance |
| `hitechcloud_ai_ssh_key` | AI Factory SSH key |
| `hitechcloud_ai_volume` | AI Factory volume |
| `hitechcloud_ai_template` | AI Factory template |
| `hitechcloud_ai_cluster` | AI Factory cluster |
| `hitechcloud_s3_bucket` | S3 bucket of a storage service |
| `hitechcloud_s3_subuser` | S3 sub-user (access key / secret key) |
| `hitechcloud_url_shortener_link` | Shortened URL (portal) |
| `hitechcloud_contact` | Account contact (create/update; API has no delete) |
| `hitechcloud_ticket` | Support ticket (destroy closes it) |
| `hitechcloud_rdns` | Reverse DNS (PTR) of a service IP |
| `hitechcloud_dnssec_key` | DNSSEC (DS) key of a registered domain |
| `hitechcloud_email_forwarding` | Email forwarding rule of a domain |
| `hitechcloud_domain_forwarding` | URL forwarding (web redirect) of a domain |
| `hitechcloud_service_autorenew` | Auto-renew flag of a service or domain |
| `hitechcloud_vm_snapshot` | Proxmox VM snapshot |
| `hitechcloud_vm_rdns` | Reverse DNS (PTR) of a VM IP |
| `hitechcloud_pve_rdns` | Reverse DNS (PTR) of a Proxmox service IP |
| `hitechcloud_ipam_rdns` | Reverse DNS (PTR) of an IPAM address |
| `hitechcloud_pve_backup` | Proxmox VE backup |
| `hitechcloud_pmg_domain` | PMG mail domain protection and transport |
| `hitechcloud_service_label` | Display label of a service |
| `hitechcloud_service_billing_cycle` | Billing cycle of a service |
| `hitechcloud_partner_lead` | Partner lead registration |
| `hitechcloud_partner_payout` | Partner wallet payout request |
| `hitechcloud_affiliate_adv_voucher` | Advanced-affiliate discount voucher |
| `hitechcloud_domain_contact_info` | Contact information of a registered domain |

## Data Sources

| Data Source | Description |
| --- | --- |
| `hitechcloud_product_groups` | Service groups and product pages (from the group SDKs) |
| `hitechcloud_group_services` | Your services in one group (compute, gpu, storage, ...) |
| `hitechcloud_subcategories`, `hitechcloud_product` | Catalogue lookup (cycles, prices, config) |
| `hitechcloud_order_quote` | Price quote before ordering |
| `hitechcloud_invoice` | One invoice |
| `hitechcloud_service_methods`, `hitechcloud_server_power` | Module routes and power state of a service |
| `hitechcloud_license`, `hitechcloud_certificate`, `hitechcloud_ssl_products` | Licence, certificate (PEM) and SSL products |
| `hitechcloud_s3_credentials` | S3 credentials of a storage service |
| `hitechcloud_cloudns_zones`, `hitechcloud_cloudns_records` | Managed DNS zones and records |
| `hitechcloud_account` | Account / billing profile |
| `hitechcloud_contacts` | Account contacts |
| `hitechcloud_services` | All services of the account |
| `hitechcloud_service` | One service by id |
| `hitechcloud_invoices` | Invoices |
| `hitechcloud_payment_methods` | Available payment methods |
| `hitechcloud_products` | Products of a category |
| `hitechcloud_certificates` | SSL certificates |
| `hitechcloud_domains` | Registered domains |
| `hitechcloud_domain` | One domain by id or name |
| `hitechcloud_domain_tlds` | Available TLDs |
| `hitechcloud_dns_zones` | DNS zones of a service (with records) |
| `hitechcloud_vms` | VMs of a service |
| `hitechcloud_ai_instance_types` | AI instance types |
| `hitechcloud_ai_ssh_keys` | AI SSH keys |
| `hitechcloud_ai_volumes` | AI volumes |
| `hitechcloud_ai_cluster_types` | AI cluster types |
| `hitechcloud_s3_buckets` | S3 buckets of a service |
| `hitechcloud_s3_subusers` | S3 sub-users of a service |
| `hitechcloud_balance` | Account balance |
| `hitechcloud_categories` | Product categories |
| `hitechcloud_payment_fees` | Payment method fees |
| `hitechcloud_whois` | WHOIS lookup for a domain |
| `hitechcloud_domain_dns_types` | DNS record types supported by a domain |
| `hitechcloud_domain_availability` | Domain availability check |
| `hitechcloud_url_shortener_links` | Shortened URLs |
| `hitechcloud_tickets` | Support tickets |
| `hitechcloud_ticket_departments` | Support departments |
| `hitechcloud_dnssec_keys` | DNSSEC keys and available flags of a domain |
| `hitechcloud_domain_contact` | Domain contacts, EPP code, lock state |
| `hitechcloud_pbs` | Proxmox Backup Server info, usage, snapshots |
| `hitechcloud_s3_connection` | S3 connection info, credentials, usage |
| `hitechcloud_pve` | Proxmox VE status, VMs, IPs, backups, snapshots |
| `hitechcloud_ipam` | IPAM IPs, subnets and reverse DNS |
| `hitechcloud_partner` | Partner profile, tiers, rate card, wallet |
| `hitechcloud_willexpired` | Expiring services/domains and invoices |
| `hitechcloud_account_logs` | Account activity log |
| `hitechcloud_locations` | Supported countries and states |
| `hitechcloud_mfa_status` | Passkey / email MFA status of a user |
| `hitechcloud_notifications` | Portal notifications |
| `hitechcloud_statuses` | Service status entries |
| `hitechcloud_news` | News and knowledgebase categories |
| `hitechcloud_server_stock` | Dedicated server stock |
| `hitechcloud_service_resources` | Service resource summary and upgrade options |
| `hitechcloud_product_config` | Order form configuration of a product |
| `hitechcloud_affiliate` | Affiliate summary, campaigns, commissions, payouts, vouchers |
| `hitechcloud_affiliate_adv` | Advanced affiliate profile, stats, referrals, vouchers |

## Importing Existing Resources

Resources support `terraform import` with composite IDs:

```sh
terraform import hitechcloud_dns_zone.example service_id/zone_id
terraform import hitechcloud_dns_record.www service_id/zone_id/record_id
terraform import hitechcloud_vm.web service_id/vm_id
terraform import hitechcloud_ai_instance.gpu service_id/instance_id
terraform import hitechcloud_s3_bucket.photos service_id/bucket_name
```

See the resource documentation under [`docs/`](docs/) for the exact import ID
format of every resource.

## Building from Source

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

## Releasing

Releases are built with [GoReleaser](https://goreleaser.com) for
`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64` and
`windows/amd64`, packaged as zips with SHA256SUMS and a GPG signature
(`terraform-registry-manifest.json`, protocol `6.0`). Pushing a `v*` tag
triggers `.github/workflows/release.yml`.

## Release Signing

Every release ships `SHA256SUMS` plus a detached GPG signature
(`SHA256SUMS.sig`). The ASCII-armored public signing key (fingerprint
`1CA3844693B18FA2FEABBC622F780BEC94499FD2`) is **not** committed to this
repository — it is kept in the environment / secret store only. See
[`docs/guides/release-signing.md`](docs/guides/release-signing.md) for how to
verify releases and how to configure the `GPG_PRIVATE_KEY` / `GPG_PASSPHRASE`
(or `PASSPHRASE`) repository secrets for your own signing key. Without
`GPG_PRIVATE_KEY` the release workflow publishes unsigned archives, which the
Terraform Registry does not accept.

## License

Mozilla Public License 2.0. See [LICENSE](LICENSE).
