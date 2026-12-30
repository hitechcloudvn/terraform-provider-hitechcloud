<p align="center"><img src="images/banner-vi.png" alt="Terraform Provider cho HiTechCloud"></p>

# Showcase: Terraform Provider cho HiTechCloud

[English](SHOWCASE.md) · **Tiếng Việt** · [Về README](../README.vi.md)

Mô tả máy chủ, tên miền, DNS và lưu trữ HiTechCloud bằng tệp Terraform.

Tải về: [PowerPoint](terraform-provider-hitechcloud-vi.pptx) · [PDF](terraform-provider-hitechcloud-vi.pdf)

## Hạ tầng có thể xem lại trước khi đổi

| Trước đây | Với dự án này |
| --- | --- |
| Sửa DNS trên cổng rồi không ai nhớ lý do | Mỗi thay đổi là một commit kèm plan |
| Dựng môi trường thứ hai bằng tay | Dùng lại tệp cũ với biến khác |
| Muốn thử là phải trả tiền | ote = true dùng sandbox, không tính phí |

## Bạn quản lý được những gì

<img src="images/features-vi.png" alt="Máy chủ; Tên miền và DNS; Lưu trữ S3; AI Factory; Dữ liệu thanh toán; Import">

## Từ tệp đến dịch vụ đang chạy

<img src="images/flow-vi.png" alt="Viết → Plan → Apply → Destroy">

## Cấu trúc kho mã

| Thành phần | Nhiệm vụ |
| --- | --- |
| provider/, resource/ | Cấu hình provider, resource và data source |
| client/ | Truy cập User API qua SDK Go |
| docs/, templates/ | Trang tài liệu do tfplugindocs sinh |
| examples/ | Ví dụ cho từng resource và kịch bản đầy đủ |
| internal/ | API giả lập và kiểm thử chấp nhận chỉ chạy trên OTE |

## Lần plan đầu tiên

1. Cài bản phát hành vào thư mục plugin trên máy
2. Đặt HITECHCLOUD_TOKEN
3. Bắt đầu với ote = true và ví dụ quickstart

```bash
VERSION=1.4.0 OS_ARCH=linux_amd64
P=terraform-provider-hitechcloud
F=${P}_${VERSION}_${OS_ARCH}.zip
curl -fLO https://github.com/hitechcloudvn/$P/releases/\
download/v$VERSION/$F
D=~/.terraform.d/plugins/registry.terraform.io/hitechcloudvn
mkdir -p $D/hitechcloud/$VERSION/$OS_ARCH
unzip -o $F -d $D/hitechcloud/$VERSION/$OS_ARCH

export HITECHCLOUD_TOKEN=hbuat_xxx
terraform init && terraform plan
```

## Đọc trước khi apply

- **Chưa có trên registry.** terraform init chưa tự tải được; hãy cài tệp ZIP từ GitHub Releases
- **Đơn hàng thật.** Trên production, resource đặt mua sẽ tạo hoá đơn; không tự hoàn tiền
- **Destroy là yêu cầu huỷ.** API không xoá được dịch vụ hay tên miền; provider gửi yêu cầu huỷ

## Xem trước bài giới thiệu

[<img src="images/deck-vi.png" alt="Xem trước bài giới thiệu">](terraform-provider-hitechcloud-vi.pdf)
