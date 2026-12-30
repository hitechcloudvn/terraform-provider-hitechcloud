<p align="center"><img src="presentation/images/banner-vi.png" alt="Terraform Provider cho HiTechCloud: Mô tả máy chủ, tên miền, DNS và lưu trữ HiTechCloud bằng tệp Terraform"></p>

# Terraform Provider cho HiTechCloud

[English](README.md) · **Tiếng Việt**

Terraform provider cho HiTechCloud User API, phiên bản 1.4.0, gồm 47 resource và 61 data source: máy chủ đám mây, máy chủ riêng, GPU, tên miền, DNS, lưu trữ S3, chứng chỉ SSL, hoá đơn và hỗ trợ. Phù hợp với đội quản lý hạ tầng bằng Git. Bạn cần Terraform 1.0 trở lên và token cá nhân; có sandbox OTE công khai để thử mà không mất phí.

**Showcase**: [tính năng, luồng xử lý, thành phần](presentation/SHOWCASE.vi.md) · **Bài giới thiệu**: [PowerPoint](presentation/terraform-provider-hitechcloud-vi.pptx), [PDF](presentation/terraform-provider-hitechcloud-vi.pdf)

<p align="center"><img src="presentation/images/features-vi.png" alt="Bạn quản lý được những gì: Máy chủ; Tên miền và DNS; Lưu trữ S3; AI Factory; Dữ liệu thanh toán; Import"></p>

## Cách hoạt động

<p align="center"><img src="presentation/images/flow-vi.png" alt="Viết → Plan → Apply → Destroy"></p>

## Yêu cầu

[![CI](https://github.com/hitechcloudvn/terraform-provider-hitechcloud/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/terraform-provider-hitechcloud/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/License-MPL--2.0-blue.svg)](LICENSE)

- Terraform 1.0 trở lên (giao thức plugin 6)
- Tài khoản HiTechCloud và token cá nhân, hoặc tài khoản demo OTE công khai
- Go 1.26 trở lên, chỉ khi tự build từ mã nguồn

Địa chỉ nguồn: `hitechcloudvn/hitechcloud`. Provider viết trên [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework).

## Cài đặt

Provider **chưa có trên Terraform Registry và OpenTofu Registry**, nên `terraform init` chưa tự tải được `hitechcloudvn/hitechcloud`. Hãy cài từ [bản phát hành trên GitHub](https://github.com/hitechcloudvn/terraform-provider-hitechcloud/releases) (tệp ZIP cho linux/darwin amd64 và arm64, windows/amd64, kèm `SHA256SUMS` và chữ ký GPG) theo một trong hai cách.

**Thư mục plugin trên máy (nên dùng; chạy được với `terraform init` và lock file).**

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

Terraform tự tìm trong `~/.terraform.d/plugins`, nên `source = "hitechcloudvn/hitechcloud"` sẽ lấy bản trên máy. Nếu muốn các provider khác vẫn tải từ registry còn provider này luôn lấy trên máy, thêm vào `~/.terraformrc` (Windows: `%APPDATA%/terraform.rc`):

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

OpenTofu dùng cùng cấu trúc, dưới `registry.opentofu.org/hitechcloudvn/hitechcloud`.

**Ghi đè khi phát triển (thử nhanh, không cần `terraform init`).** Giải nén tệp chạy vào thư mục bất kỳ (hoặc `make build`) rồi trỏ Terraform tới đó:

```hcl
provider_installation {
  dev_overrides {
    "hitechcloudvn/hitechcloud" = "/path/to/folder/with/terraform-provider-hitechcloud"
  }
  direct {}
}
```

Khi provider có trên registry, chỉ cần `terraform init` và bỏ cả hai đoạn trên.

## Xác thực

Provider gọi **User API** công khai của HiTechCloud qua SDK Go chính thức ([`hitechcloud-sdk/sdk/go/v2`](https://github.com/hitechcloudvn/hitechcloud-sdk)): gửi JSON, thử lại khi gặp HTTP 429 (theo `Retry-After`) và khi yêu cầu đọc gặp lỗi tạm thời, tự làm mới token một lần khi gặp 401.

Nên dùng **token cá nhân** (`hbuat_...`) tạo trên my.hitechcloud.vn:

```sh
export HITECHCLOUD_TOKEN="hbuat_..."
```

Vẫn dùng được `username`/`password` (`HITECHCLOUD_USERNAME`/`HITECHCLOUD_PASSWORD`), hoặc `token` phiên kèm `refresh_token` (`HITECHCLOUD_REFRESH_TOKEN`). Không ghi thông tin đăng nhập vào tệp Terraform.

## Cấu hình provider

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
  # token           = "hbuat_..."  # hoặc HITECHCLOUD_TOKEN
  # base_url        = "production" # hoặc HITECHCLOUD_API_URL; "ote" hoặc URL bất kỳ (tự thêm /api)
  # ote             = true         # hoặc HITECHCLOUD_OTE=true -> https://ote.hitechcloud.vn/api
  # max_retries     = 3            # hoặc HITECHCLOUD_MAX_RETRIES (0 là không thử lại)
  # request_timeout = "60s"        # hoặc HITECHCLOUD_REQUEST_TIMEOUT
  # endpoint        = "..."        # tên cũ của base_url (HITECHCLOUD_ENDPOINT)
}
```

## Sandbox OTE

`ote = true` trỏ provider tới `https://ote.hitechcloud.vn/api`. Sandbox nhận mọi thao tác ghi (đặt mua, thanh toán, đăng ký tên miền, bật tắt máy), giữ trạng thái mô phỏng nhất quán và **không tính tiền**. Có tài khoản demo công khai: `demo@ote.hitechcloud.vn` / `ote-demo-2026`. Xem [`examples/full/ote-quickstart`](examples/full/ote-quickstart).

## Chi phí

Các resource đặt mua (`hitechcloud_service`, `hitechcloud_cloud_server`, `hitechcloud_dedicated_server`, `hitechcloud_gpu_server`, `hitechcloud_storage_service`, `hitechcloud_hosting`, `hitechcloud_license`, `hitechcloud_domain`, `hitechcloud_ssl_certificate`) tạo **đơn hàng và hoá đơn thật** trên production. `pay_with_balance = true` trả hoá đơn ngay bằng số dư; nếu không, hoá đơn chờ thanh toán trên my.hitechcloud.vn.

User API không xoá được dịch vụ hay tên miền: `terraform destroy` gửi **yêu cầu huỷ** (với tên miền là tắt tự gia hạn) và hiện cảnh báo. Không có khoản nào tự hoàn lại.

## Ví dụ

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

## Resource

Mỗi tên dẫn tới trang mô tả tham số, thuộc tính và cách import (tiếng Anh).

| Mảng | Tên (thêm tiền tố `hitechcloud_`) |
|---|---|
| Đặt mua dịch vụ | [`service`](docs/resources/service.md), [`cloud_server`](docs/resources/cloud_server.md), [`dedicated_server`](docs/resources/dedicated_server.md), [`gpu_server`](docs/resources/gpu_server.md), [`storage_service`](docs/resources/storage_service.md), [`hosting`](docs/resources/hosting.md), [`license`](docs/resources/license.md), [`domain`](docs/resources/domain.md), [`ssl_certificate`](docs/resources/ssl_certificate.md) |
| Cài đặt dịch vụ | [`service_label`](docs/resources/service_label.md), [`service_billing_cycle`](docs/resources/service_billing_cycle.md), [`service_autorenew`](docs/resources/service_autorenew.md), [`service_ip`](docs/resources/service_ip.md), [`rdns`](docs/resources/rdns.md), [`ipam_rdns`](docs/resources/ipam_rdns.md) |
| Máy ảo | [`vm`](docs/resources/vm.md), [`vm_interface`](docs/resources/vm_interface.md), [`vm_firewall_rule`](docs/resources/vm_firewall_rule.md), [`vm_snapshot`](docs/resources/vm_snapshot.md), [`pve_snapshot`](docs/resources/pve_snapshot.md), [`pve_backup`](docs/resources/pve_backup.md), [`pve_rdns`](docs/resources/pve_rdns.md) |
| Tên miền | [`domain_settings`](docs/resources/domain_settings.md), [`domain_contact_info`](docs/resources/domain_contact_info.md), [`domain_dns_record`](docs/resources/domain_dns_record.md), [`domain_forwarding`](docs/resources/domain_forwarding.md), [`email_forwarding`](docs/resources/email_forwarding.md), [`dnssec_key`](docs/resources/dnssec_key.md) |
| DNS | [`dns_zone`](docs/resources/dns_zone.md), [`dns_record`](docs/resources/dns_record.md), [`cloudns_record`](docs/resources/cloudns_record.md) |
| Lưu trữ S3 | [`s3_bucket`](docs/resources/s3_bucket.md), [`s3_access_key`](docs/resources/s3_access_key.md), [`s3_subuser`](docs/resources/s3_subuser.md) |
| AI Factory | [`ai_instance`](docs/resources/ai_instance.md), [`ai_ssh_key`](docs/resources/ai_ssh_key.md), [`ai_volume`](docs/resources/ai_volume.md), [`ai_template`](docs/resources/ai_template.md), [`ai_cluster`](docs/resources/ai_cluster.md) |
| Tài khoản và đối tác | [`contact`](docs/resources/contact.md), [`ticket`](docs/resources/ticket.md), [`url_shortener_link`](docs/resources/url_shortener_link.md), [`pmg_domain`](docs/resources/pmg_domain.md), [`partner_lead`](docs/resources/partner_lead.md), [`partner_payout`](docs/resources/partner_payout.md), [`affiliate_adv_voucher`](docs/resources/affiliate_adv_voucher.md) |
| Không còn dùng | [`vm_rdns`](docs/resources/vm_rdns.md) |

`vm_rdns` không còn dùng vì User API không có rDNS theo từng VM; hãy dùng `rdns`. Liên hệ chỉ tạo và sửa được, không xoá được; destroy một ticket là đóng ticket đó.

## Data source

| Mảng | Tên (thêm tiền tố `hitechcloud_`) |
|---|---|
| Danh mục và giá | [`categories`](docs/data-sources/categories.md), [`subcategories`](docs/data-sources/subcategories.md), [`products`](docs/data-sources/products.md), [`product`](docs/data-sources/product.md), [`product_config`](docs/data-sources/product_config.md), [`product_groups`](docs/data-sources/product_groups.md), [`order_quote`](docs/data-sources/order_quote.md), [`server_stock`](docs/data-sources/server_stock.md), [`ssl_products`](docs/data-sources/ssl_products.md) |
| Dịch vụ | [`services`](docs/data-sources/services.md), [`service`](docs/data-sources/service.md), [`group_services`](docs/data-sources/group_services.md), [`service_methods`](docs/data-sources/service_methods.md), [`service_resources`](docs/data-sources/service_resources.md), [`server_power`](docs/data-sources/server_power.md), [`willexpired`](docs/data-sources/willexpired.md), [`statuses`](docs/data-sources/statuses.md), [`license`](docs/data-sources/license.md) |
| Thanh toán và tài khoản | [`account`](docs/data-sources/account.md), [`balance`](docs/data-sources/balance.md), [`invoices`](docs/data-sources/invoices.md), [`invoice`](docs/data-sources/invoice.md), [`payment_methods`](docs/data-sources/payment_methods.md), [`payment_fees`](docs/data-sources/payment_fees.md), [`account_logs`](docs/data-sources/account_logs.md), [`contacts`](docs/data-sources/contacts.md), [`notifications`](docs/data-sources/notifications.md), [`locations`](docs/data-sources/locations.md), [`partner`](docs/data-sources/partner.md), [`affiliate`](docs/data-sources/affiliate.md), [`affiliate_adv`](docs/data-sources/affiliate_adv.md) |
| Tên miền và DNS | [`domains`](docs/data-sources/domains.md), [`domain`](docs/data-sources/domain.md), [`domain_tlds`](docs/data-sources/domain_tlds.md), [`domain_availability`](docs/data-sources/domain_availability.md), [`domain_contact`](docs/data-sources/domain_contact.md), [`domain_dns_types`](docs/data-sources/domain_dns_types.md), [`dnssec_keys`](docs/data-sources/dnssec_keys.md), [`dns_zones`](docs/data-sources/dns_zones.md), [`cloudns_zones`](docs/data-sources/cloudns_zones.md), [`cloudns_records`](docs/data-sources/cloudns_records.md), [`whois`](docs/data-sources/whois.md) |
| Máy chủ và mạng | [`vms`](docs/data-sources/vms.md), [`pve`](docs/data-sources/pve.md), [`ipam`](docs/data-sources/ipam.md) |
| Lưu trữ và chứng chỉ | [`s3_buckets`](docs/data-sources/s3_buckets.md), [`s3_connection`](docs/data-sources/s3_connection.md), [`s3_credentials`](docs/data-sources/s3_credentials.md), [`s3_subusers`](docs/data-sources/s3_subusers.md), [`certificates`](docs/data-sources/certificates.md), [`certificate`](docs/data-sources/certificate.md) |
| AI Factory | [`ai_instance_types`](docs/data-sources/ai_instance_types.md), [`ai_cluster_types`](docs/data-sources/ai_cluster_types.md), [`ai_ssh_keys`](docs/data-sources/ai_ssh_keys.md), [`ai_volumes`](docs/data-sources/ai_volumes.md) |
| Hỗ trợ và cổng | [`tickets`](docs/data-sources/tickets.md), [`ticket_departments`](docs/data-sources/ticket_departments.md), [`news`](docs/data-sources/news.md), [`url_shortener_links`](docs/data-sources/url_shortener_links.md) |
| Không còn dùng | [`pbs`](docs/data-sources/pbs.md), [`mfa_status`](docs/data-sources/mfa_status.md) |

`pbs` và `mfa_status` không còn dùng: User API không có các route này nên khi đọc sẽ báo lỗi rõ ràng.

## Import dịch vụ đang có

Dùng `terraform import` với mã ghép:

```sh
terraform import hitechcloud_dns_zone.example service_id/zone_id
terraform import hitechcloud_dns_record.www service_id/zone_id/record_id
terraform import hitechcloud_vm.web service_id/vm_id
terraform import hitechcloud_ai_instance.gpu service_id/instance_id
terraform import hitechcloud_s3_bucket.photos service_id/bucket_name
```

Định dạng mã của từng resource nằm trong [tài liệu provider](docs/index.md).

## Build từ mã nguồn

```sh
git clone https://github.com/hitechcloudvn/terraform-provider-hitechcloud.git
cd terraform-provider-hitechcloud
make build        # build cho máy hiện tại
make install      # cài vào ~/.terraform.d/plugins để dùng trên máy
```

## Kiểm thử

```sh
make test      # kiểm thử đơn vị và resource với API giả lập (cần có terraform trong PATH)
make testacc   # kiểm thử chấp nhận, CHỈ trên OTE (TF_ACC=1, HITECHCLOUD_TOKEN của OTE)
make docs      # sinh lại docs/ bằng tfplugindocs
```

Kiểm thử chấp nhận nằm trong `internal/acctest` và từ chối chạy với host khác `ote.hitechcloud.vn`. Trên CI, phần này chạy khi kho mã có secret `HITECHCLOUD_OTE_TOKEN` hoặc `HITECHCLOUD_OTE_USERNAME`/`HITECHCLOUD_OTE_PASSWORD` (mỗi lần chạy đăng nhập một lần).

## Phát hành và chữ ký

Đẩy tag `v*` sẽ chạy `.github/workflows/release.yml`. [GoReleaser](https://goreleaser.com) build tệp ZIP cho linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 và windows/amd64, kèm `terraform-registry-manifest.json` (giao thức 6.0).

Mỗi bản phát hành có `SHA256SUMS` và chữ ký GPG `SHA256SUMS.sig`. Khoá công khai dùng để ký có dấu vân tay `1CA3844693B18FA2FEABBC622F780BEC94499FD2` và **không** được commit vào kho mã. Cách kiểm chữ ký và cách đặt secret `GPG_PRIVATE_KEY`, `GPG_PASSPHRASE` (hoặc `PASSPHRASE`) cho khoá của bạn: [`docs/guides/release-signing.md`](docs/guides/release-signing.md). Thiếu `GPG_PRIVATE_KEY`, workflow phát hành tệp không ký và Terraform Registry sẽ không nhận.

## Giấy phép

Mozilla Public License 2.0, xem [LICENSE](LICENSE).

## Tài liệu dự án

[Giấy phép](LICENSE) · [Chính sách bảo mật](SECURITY.md) · [Đóng góp](CONTRIBUTING.md) · [Quy tắc ứng xử](CODE_OF_CONDUCT.md) · [Hỗ trợ](SUPPORT.md) · [Nhật ký thay đổi](CHANGELOG.md)
