---
page_title: "Release Notes"
subcategory: "Guides"
description: |-
  Release notes for the HiTechCloud Terraform provider.
---

# Release Notes

## 1.4.0

Every API call is now checked against the real User API specification. Fixed
routes: domain sync (`POST`), server bandwidth, VM interface IPs. Deprecated
(clear "not available in the HiTechCloud User API" diagnostic instead of a 404):
data sources `hitechcloud_pbs` and `hitechcloud_mfa_status`, resource `hitechcloud_vm_rdns` (use
`hitechcloud_rdns`), attribute `images` of `hitechcloud_service_resources`.
Installation is from GitHub Releases until the provider is on the registries.

## 1.3.0

Full service coverage through the public User API and the official Go SDK
(`hitechcloud-sdk/sdk/go/v2`): **47 resources, 61 data sources**.

- Order and manage services: `hitechcloud_service` (any product),
  `hitechcloud_cloud_server`, `hitechcloud_dedicated_server`,
  `hitechcloud_gpu_server`, `hitechcloud_storage_service`, `hitechcloud_hosting`,
  `hitechcloud_license`, `hitechcloud_domain`, `hitechcloud_ssl_certificate`.
  These create **billable orders** on production (`pay_with_balance` pays from
  credit). Destroy sends a cancellation request; nothing is deleted instantly.
- `ote = true` targets the OTE sandbox, where every write is simulated.
- Write requests use JSON bodies (fixes parameters ignored by the API), retry
  on 429. See the CHANGELOG for details.

## 1.0.0

First stable release of the HiTechCloud Terraform provider, covering the
HiTechCloud User API (`https://api.hitechcloud.vn`):

- **19 resources**: DNS zones/records, domain DNS records and settings, VMs,
  VM interfaces, firewall rules, service IPs and rDNS, AI Factory instances,
  SSH keys, volumes, templates and clusters, S3 buckets and sub-users, account
  contacts, support tickets and URL shortener links.
- **30 data sources** across account, billing, domains, DNS, compute, AI
  Factory, storage, portal and support.
- Bearer-token authentication via `token` or `HITECHCLOUD_TOKEN`, configurable
  `endpoint` and `request_timeout`.
- Releases are built for `linux/amd64`, `linux/arm64`, `darwin/amd64`,
  `darwin/arm64` and `windows/amd64` with GPG-signed checksums (protocol 6.0).

See [CHANGELOG.md](https://github.com/hitechcloudvn/terraform-provider-hitechcloud/blob/main/CHANGELOG.md)
for the full list.
