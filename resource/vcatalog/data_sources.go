// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

// Package vcatalog holds read-only data sources added in v2: catalogue
// (subcategories, single product, product groups, order quote), invoice,
// service methods/power, licence, SSL, S3 credentials and ClouDNS lookups.
package vcatalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/common"
)

func str(d string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, MarkdownDescription: d}
}

func reqStr(d string) schema.StringAttribute {
	return schema.StringAttribute{Required: true, MarkdownDescription: d}
}

func strMap(d string) schema.MapAttribute {
	return schema.MapAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: d}
}

// rawJSON renders any decoded value as compact JSON ("" for nil).
func rawJSON(v any) types.String {
	if v == nil {
		return types.StringNull()
	}
	b, err := json.Marshal(v)
	if err != nil {
		return types.StringNull()
	}
	return types.StringValue(string(b))
}

// ---------------------------------------------------------------------------
// hitechcloud_invoice
// ---------------------------------------------------------------------------

type invoiceModel struct {
	ID       types.String `tfsdk:"id"`
	Status   types.String `tfsdk:"status"`
	Date     types.String `tfsdk:"date"`
	DueDate  types.String `tfsdk:"due_date"`
	DatePaid types.String `tfsdk:"date_paid"`
	Subtotal types.String `tfsdk:"subtotal"`
	Total    types.String `tfsdk:"total"`
	Credit   types.String `tfsdk:"credit"`
	Currency types.String `tfsdk:"currency"`
	Items    types.List   `tfsdk:"items"`
	Raw      types.String `tfsdk:"raw_json"`
}

// InvoiceDataSource returns the hitechcloud_invoice data source.
func InvoiceDataSource() datasource.DataSource {
	return &common.SimpleDataSource[invoiceModel]{
		TypeSuffix: "_invoice",
		Spec: schema.Schema{
			MarkdownDescription: "Reads one invoice (`GET /invoice/{id}`), e.g. the `invoice_id` of an order made by `hitechcloud_service`.",
			Attributes: map[string]schema.Attribute{
				"id":        reqStr("Invoice ID."),
				"status":    str("`Paid`, `Unpaid`, `Cancelled`, ..."),
				"date":      str("Issue date."),
				"due_date":  str("Due date."),
				"date_paid": str("Payment date."),
				"subtotal":  str("Subtotal."),
				"total":     str("Total."),
				"credit":    str("Credit applied."),
				"currency":  str("Currency code."),
				"items":     schema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "Item descriptions."},
				"raw_json":  str("Full invoice object as JSON."),
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *invoiceModel, diags *diag.Diagnostics) {
			inv, err := c.GetInvoiceRaw(ctx, m.ID.ValueString())
			if err != nil {
				diags.AddError("Error reading invoice", err.Error())
				return
			}
			m.Status = common.StringOrNull(client.FirstString(inv, "status"))
			m.Date = common.StringOrNull(client.FirstString(inv, "date"))
			m.DueDate = common.StringOrNull(client.FirstString(inv, "duedate", "due_date"))
			m.DatePaid = common.StringOrNull(client.FirstString(inv, "datepaid", "date_paid"))
			m.Subtotal = common.StringOrNull(client.FirstString(inv, "subtotal"))
			m.Total = common.StringOrNull(client.FirstString(inv, "total"))
			m.Credit = common.StringOrNull(client.FirstString(inv, "credit"))
			m.Currency = common.StringOrNull(client.FirstString(inv, "currency", "currency_code"))
			var items []string
			for _, it := range client.ExtractList(client.First(inv, "items")) {
				items = append(items, client.FirstString(it, "description", "name", "type"))
			}
			m.Items = common.ListStrings(items)
			m.Raw = rawJSON(inv)
		},
	}
}

// ---------------------------------------------------------------------------
// hitechcloud_subcategories
// ---------------------------------------------------------------------------

type categoryItem struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Slug        types.String `tfsdk:"slug"`
	Description types.String `tfsdk:"description"`
}

type subcategoriesModel struct {
	CategoryID    types.String   `tfsdk:"category_id"`
	ID            types.String   `tfsdk:"id"`
	Subcategories []categoryItem `tfsdk:"subcategories"`
}

func categoryFrom(v any) categoryItem {
	return categoryItem{
		ID:          types.StringValue(client.FirstString(v, "id", "category_id")),
		Name:        types.StringValue(client.FirstString(v, "name", "title")),
		Slug:        types.StringValue(client.FirstString(v, "slug", "url", "category_url")),
		Description: types.StringValue(client.FirstString(v, "description")),
	}
}

// SubcategoriesDataSource returns the hitechcloud_subcategories data source.
func SubcategoriesDataSource() datasource.DataSource {
	return &common.SimpleDataSource[subcategoriesModel]{
		TypeSuffix: "_subcategories",
		Spec: schema.Schema{
			MarkdownDescription: "Lists the subcategories of a product category (`subcategories` of `GET /category`). " +
				"Products live in leaf categories: pass a subcategory `id` to `hitechcloud_products`.",
			Attributes: map[string]schema.Attribute{
				"category_id": reqStr("Parent category ID (from `hitechcloud_categories`)."),
				"id":          str("Same as `category_id`."),
				"subcategories": schema.ListNestedAttribute{
					Computed: true,
					NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
						"id": str("Subcategory ID."), "name": str("Name."), "slug": str("Slug."), "description": str("Description."),
					}},
					MarkdownDescription: "Subcategories (empty when the category is a leaf).",
				},
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *subcategoriesModel, diags *diag.Diagnostics) {
			var raw any
			if err := c.Get(ctx, "/api/category", nil, &raw); err != nil {
				diags.AddError("Error reading categories", err.Error())
				return
			}
			m.ID = m.CategoryID
			m.Subcategories = []categoryItem{}
			var walk func(list []any) bool
			walk = func(list []any) bool {
				for _, it := range list {
					if client.FirstString(it, "id", "category_id") == m.CategoryID.ValueString() {
						for _, sub := range client.ExtractList(client.First(it, "subcategories", "children")) {
							m.Subcategories = append(m.Subcategories, categoryFrom(sub))
						}
						return true
					}
					if walk(client.ExtractList(client.First(it, "subcategories", "children"))) {
						return true
					}
				}
				return false
			}
			if !walk(client.ExtractList(raw, "categories")) {
				diags.AddError("Category not found", fmt.Sprintf("No category with ID %s.", m.CategoryID.ValueString()))
			}
		},
	}
}

// ---------------------------------------------------------------------------
// hitechcloud_product
// ---------------------------------------------------------------------------

type productModel struct {
	ProductID   types.String `tfsdk:"product_id"`
	CategoryID  types.String `tfsdk:"category_id"`
	Name        types.String `tfsdk:"name"`
	ID          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
	Cycles      types.Map    `tfsdk:"cycles"`
	Config      types.String `tfsdk:"config_json"`
}

// ProductDataSource returns the hitechcloud_product data source.
func ProductDataSource() datasource.DataSource {
	return &common.SimpleDataSource[productModel]{
		TypeSuffix: "_product",
		Spec: schema.Schema{
			MarkdownDescription: "Looks up one orderable product: by `product_id`, or by `name` inside `category_id`. " +
				"Returns its billing cycles with prices and the full order form (`GET /order/{product_id}`) to build " +
				"the `cycle` and `custom` arguments of `hitechcloud_service` and the typed service resources.",
			Attributes: map[string]schema.Attribute{
				"product_id":  schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Product ID."},
				"category_id": schema.StringAttribute{Optional: true, MarkdownDescription: "Leaf category ID, required with `name`."},
				"name":        schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "Exact product name (case-insensitive), with `category_id`."},
				"id":          str("Product ID."),
				"description": str("Description."),
				"cycles":      strMap("Billing cycle symbol => price (from the order form)."),
				"config_json": str("Full order form (`GET /order/{product_id}`) as JSON: cycles, config options, addons."),
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *productModel, diags *diag.Diagnostics) {
			pid := m.ProductID.ValueString()
			if pid == "" {
				if m.CategoryID.ValueString() == "" || m.Name.ValueString() == "" {
					diags.AddError("Missing arguments", "Set product_id, or category_id and name.")
					return
				}
				products, err := c.ListProducts(ctx, m.CategoryID.ValueString())
				if err != nil {
					diags.AddError("Error listing products", err.Error())
					return
				}
				for _, p := range products {
					if strings.EqualFold(p.Name, m.Name.ValueString()) {
						pid = p.ID
						m.Description = common.StringOrNull(p.Description)
						break
					}
				}
				if pid == "" {
					diags.AddError("Product not found", fmt.Sprintf("No product named %q in category %s.", m.Name.ValueString(), m.CategoryID.ValueString()))
					return
				}
			}
			cfg, err := c.GetProductConfig(ctx, pid)
			if err != nil {
				diags.AddError("Error reading product", err.Error())
				return
			}
			prod := cfg
			if inner, ok := client.AsMap(client.First(cfg, "product")); ok {
				prod = inner
			}
			m.ProductID = types.StringValue(pid)
			m.ID = types.StringValue(pid)
			if n := client.FirstString(prod, "name"); n != "" {
				m.Name = types.StringValue(n)
			} else if m.Name.IsUnknown() || m.Name.IsNull() {
				m.Name = types.StringNull()
			}
			if m.Description.IsNull() || m.Description.IsUnknown() {
				m.Description = common.StringOrNull(client.FirstString(prod, "description"))
			}
			cycles := map[string]string{}
			if cm, ok := client.AsMap(client.First(prod, "periods", "cycles", "prices", "pricing")); ok {
				for k, v := range cm {
					if s := client.FirstString(map[string]any{"v": v}, "v", "v.price", "v.amount"); s != "" {
						cycles[k] = s
					}
				}
			}
			for _, it := range client.ExtractList(client.First(prod, "periods", "cycles")) {
				if k := client.FirstString(it, "cycle", "period", "symbol"); k != "" {
					cycles[k] = client.FirstString(it, "price", "amount", "total")
				}
			}
			m.Cycles = common.MapStrings(cycles)
			m.Config = rawJSON(cfg)
		},
	}
}

// ---------------------------------------------------------------------------
// hitechcloud_order_quote
// ---------------------------------------------------------------------------

type quoteModel struct {
	ProductID types.String `tfsdk:"product_id"`
	Cycle     types.String `tfsdk:"cycle"`
	Domain    types.String `tfsdk:"domain"`
	Custom    types.Map    `tfsdk:"custom"`
	PayMethod types.String `tfsdk:"pay_method"`
	ID        types.String `tfsdk:"id"`
	Valid     types.Bool   `tfsdk:"valid"`
	Total     types.String `tfsdk:"total"`
	Raw       types.String `tfsdk:"raw_json"`
}

// OrderQuoteDataSource returns the hitechcloud_order_quote data source.
func OrderQuoteDataSource() datasource.DataSource {
	return &common.SimpleDataSource[quoteModel]{
		TypeSuffix: "_order_quote",
		Spec: schema.Schema{
			MarkdownDescription: "Prices an order **without placing it** (`POST /quote`, read-only). Use it to check what " +
				"a `hitechcloud_service` (or typed service resource) will cost before applying.",
			Attributes: map[string]schema.Attribute{
				"product_id": reqStr("Product ID."),
				"cycle":      schema.StringAttribute{Optional: true, MarkdownDescription: "Billing cycle symbol."},
				"domain":     schema.StringAttribute{Optional: true, MarkdownDescription: "Domain / hostname."},
				"custom":     schema.MapAttribute{Optional: true, ElementType: types.StringType, MarkdownDescription: "Configurable options."},
				"pay_method": schema.StringAttribute{Optional: true, MarkdownDescription: "Payment method ID (affects fees)."},
				"id":         str("Same as `product_id`."),
				"valid":      schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the item is orderable as configured."},
				"total":      str("Total due today."),
				"raw_json":   str("Full quote as JSON (recurring prices, taxes)."),
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *quoteModel, diags *diag.Diagnostics) {
			item := map[string]any{"product_id": m.ProductID.ValueString()}
			if v := m.Cycle.ValueString(); v != "" {
				item["cycle"] = v
			}
			if v := m.Domain.ValueString(); v != "" {
				item["domain"] = v
			}
			if custom, d := common.StringsFromMap(ctx, m.Custom); len(custom) > 0 {
				diags.Append(d...)
				item["custom"] = custom
			}
			body := map[string]any{"items": []any{item}}
			if v := m.PayMethod.ValueString(); v != "" {
				body["pay_method"] = v
			}
			var raw any
			if err := c.DoJSON(ctx, http.MethodPost, "/api/quote", body, &raw); err != nil {
				diags.AddError("Error requesting quote", err.Error())
				return
			}
			m.ID = m.ProductID
			m.Total = common.StringOrNull(client.FirstString(raw, "summary.total", "total"))
			m.Valid = types.BoolValue(client.FirstBool(raw, "items.0.valid") || client.FirstString(raw, "items.0.valid") == "")
			m.Raw = rawJSON(raw)
		},
	}
}

// ---------------------------------------------------------------------------
// hitechcloud_service_methods / hitechcloud_server_power
// ---------------------------------------------------------------------------

type methodsModel struct {
	ServiceID   types.String `tfsdk:"service_id"`
	ID          types.String `tfsdk:"id"`
	Routes      types.List   `tfsdk:"routes"`
	PowerDriver types.String `tfsdk:"power_driver"`
	Reinstall   types.Bool   `tfsdk:"reinstall"`
	S3          types.Bool   `tfsdk:"s3"`
}

// ServiceMethodsDataSource returns the hitechcloud_service_methods data source.
func ServiceMethodsDataSource() datasource.DataSource {
	return &common.SimpleDataSource[methodsModel]{
		TypeSuffix: "_service_methods",
		Spec: schema.Schema{
			MarkdownDescription: "Lists what a service supports through the User API (`GET /service/{id}/methods`) " +
				"and summarises the capabilities the typed resources rely on.",
			Attributes: map[string]schema.Attribute{
				"service_id":   reqStr("Service ID."),
				"id":           str("Same as `service_id`."),
				"routes":       schema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "`METHOD /route` entries."},
				"power_driver": str("Detected power route family, empty when the service has no power control."),
				"reinstall":    schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether `POST /service/{id}/reinstall` is available."},
				"s3":           schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the service is an S3 storage service."},
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *methodsModel, diags *diag.Diagnostics) {
			routes, err := c.ServiceRoutes(ctx, m.ServiceID.ValueString())
			if err != nil {
				diags.AddError("Error reading service methods", err.Error())
				return
			}
			m.ID = m.ServiceID
			m.Routes = common.ListStrings(client.SortedRoutes(routes))
			m.PowerDriver = types.StringValue(client.DetectPowerDriver(routes))
			m.Reinstall = types.BoolValue(routes["POST /service/@id/reinstall"])
			m.S3 = types.BoolValue(routes["GET /service/@id/s3"])
		},
	}
}

type powerModel struct {
	ServiceID   types.String `tfsdk:"service_id"`
	ID          types.String `tfsdk:"id"`
	PowerState  types.String `tfsdk:"power_state"`
	PowerDriver types.String `tfsdk:"power_driver"`
}

// ServerPowerDataSource returns the hitechcloud_server_power data source.
func ServerPowerDataSource() datasource.DataSource {
	return &common.SimpleDataSource[powerModel]{
		TypeSuffix: "_server_power",
		Spec: schema.Schema{
			MarkdownDescription: "Reads the power state of any cloud, dedicated or GPU server service, whatever its provisioning module.",
			Attributes: map[string]schema.Attribute{
				"service_id":   reqStr("Service ID."),
				"id":           str("Same as `service_id`."),
				"power_state":  str("`running`, `stopped` or empty when unknown."),
				"power_driver": str("Power route family used."),
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *powerModel, diags *diag.Diagnostics) {
			id := m.ServiceID.ValueString()
			routes, err := c.ServiceRoutes(ctx, id)
			if err != nil {
				diags.AddError("Error reading service methods", err.Error())
				return
			}
			driver := client.DetectPowerDriver(routes)
			m.ID = m.ServiceID
			m.PowerDriver = types.StringValue(driver)
			if driver == "" {
				diags.AddError("No power control", fmt.Sprintf("Service %s exposes no power route in the User API.", id))
				return
			}
			st, err := c.GetPowerState(ctx, id, driver)
			if err != nil {
				diags.AddError("Error reading power state", err.Error())
				return
			}
			m.PowerState = types.StringValue(st)
		},
	}
}

// ---------------------------------------------------------------------------
// hitechcloud_license
// ---------------------------------------------------------------------------

type licenseModel struct {
	ServiceID types.String `tfsdk:"service_id"`
	ID        types.String `tfsdk:"id"`
	Status    types.String `tfsdk:"status"`
	Details   types.Map    `tfsdk:"details"`
	Key       types.String `tfsdk:"license_key"`
}

// LicenseDataSource returns the hitechcloud_license data source.
func LicenseDataSource() datasource.DataSource {
	return &common.SimpleDataSource[licenseModel]{
		TypeSuffix: "_license",
		Spec: schema.Schema{
			MarkdownDescription: "Reads the licence record and key of a software licence service " +
				"(`licensing/details`, `licensing/status`, `openproviderlicenses/details|key`, whichever the service exposes).",
			Attributes: map[string]schema.Attribute{
				"service_id":  reqStr("Licence service ID."),
				"id":          str("Same as `service_id`."),
				"status":      str("Licence status when exposed."),
				"details":     strMap("Flat licence record."),
				"license_key": schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Licence key when exposed."},
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *licenseModel, diags *diag.Diagnostics) {
			id := m.ServiceID.ValueString()
			routes, err := c.ServiceRoutes(ctx, id)
			if err != nil {
				diags.AddError("Error reading service methods", err.Error())
				return
			}
			m.ID = m.ServiceID
			det, err := c.GetLicenseDetails(ctx, id, routes)
			if err != nil {
				diags.AddError("Error reading licence", err.Error())
				return
			}
			m.Details = common.MapStrings(client.StringMap(det))
			m.Status = common.StringOrNull(client.FirstString(det, "status", "state"))
			if routes["GET /service/@id/licensing/status"] {
				var raw any
				if err := c.Get(ctx, "/api/service/"+client.PathEscape(id)+"/licensing/status", nil, &raw); err == nil {
					if s := client.FirstString(raw, "status", "state"); s != "" {
						m.Status = types.StringValue(s)
					}
				}
			}
			key, err := c.GetLicenseKey(ctx, id, routes)
			if err != nil {
				diags.AddWarning("Licence key not readable", err.Error())
			}
			m.Key = common.StringOrNull(key)
		},
	}
}

// ---------------------------------------------------------------------------
// hitechcloud_certificate / hitechcloud_ssl_products
// ---------------------------------------------------------------------------

type certModel struct {
	ID      types.String `tfsdk:"id"`
	Domain  types.String `tfsdk:"domain"`
	Status  types.String `tfsdk:"status"`
	Type    types.String `tfsdk:"type"`
	Expires types.String `tfsdk:"expires"`
	CRT     types.String `tfsdk:"certificate_pem"`
}

// CertificateDataSource returns the hitechcloud_certificate data source.
func CertificateDataSource() datasource.DataSource {
	return &common.SimpleDataSource[certModel]{
		TypeSuffix: "_certificate",
		Spec: schema.Schema{
			MarkdownDescription: "Reads one SSL certificate (`GET /certificate/{id}`) and, once issued, its PEM (`GET /certificate/{id}/crt`).",
			Attributes: map[string]schema.Attribute{
				"id":              reqStr("Certificate ID."),
				"domain":          str("Common name."),
				"status":          str("Status."),
				"type":            str("Product / type."),
				"expires":         str("Expiry date."),
				"certificate_pem": str("Issued certificate (empty until issued)."),
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *certModel, diags *diag.Diagnostics) {
			cert, err := c.GetCertificate(ctx, m.ID.ValueString())
			if err != nil {
				diags.AddError("Error reading certificate", err.Error())
				return
			}
			m.Domain = common.StringOrNull(cert.Domain)
			m.Status = common.StringOrNull(cert.Status)
			m.Type = common.StringOrNull(cert.Type)
			m.Expires = common.StringOrNull(cert.Expires)
			m.CRT = types.StringNull()
			if pem, err := c.DownloadCertificate(ctx, m.ID.ValueString()); err == nil {
				m.CRT = common.StringOrNull(strings.TrimSpace(string(pem)))
			}
		},
	}
}

type sslProductsModel struct {
	ID       types.String `tfsdk:"id"`
	Products []sslItem    `tfsdk:"products"`
}

type sslItem struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
	Raw  types.String `tfsdk:"raw_json"`
}

// SSLProductsDataSource returns the hitechcloud_ssl_products data source.
func SSLProductsDataSource() datasource.DataSource {
	return &common.SimpleDataSource[sslProductsModel]{
		TypeSuffix: "_ssl_products",
		Spec: schema.Schema{
			MarkdownDescription: "Lists the SSL certificates available for purchase (`GET /certificate/order`).",
			Attributes: map[string]schema.Attribute{
				"id": str("Constant `ssl_products`."),
				"products": schema.ListNestedAttribute{
					Computed: true,
					NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
						"id": str("Product ID (use as `product_id` of `hitechcloud_ssl_certificate`)."), "name": str("Name."), "raw_json": str("Full entry (prices, periods) as JSON."),
					}},
					MarkdownDescription: "Certificate products.",
				},
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *sslProductsModel, diags *diag.Diagnostics) {
			list, err := c.ListCertificateProducts(ctx)
			if err != nil {
				diags.AddError("Error listing certificate products", err.Error())
				return
			}
			m.ID = types.StringValue("ssl_products")
			m.Products = []sslItem{}
			for _, it := range list {
				m.Products = append(m.Products, sslItem{
					ID:   types.StringValue(client.FirstString(it, "id", "product_id")),
					Name: types.StringValue(client.FirstString(it, "name", "title")),
					Raw:  rawJSON(it),
				})
			}
		},
	}
}

// ---------------------------------------------------------------------------
// hitechcloud_s3_credentials
// ---------------------------------------------------------------------------

type s3CredModel struct {
	ServiceID types.String `tfsdk:"service_id"`
	ID        types.String `tfsdk:"id"`
	AccessKey types.String `tfsdk:"access_key"`
	SecretKey types.String `tfsdk:"secret_key"`
	Endpoint  types.String `tfsdk:"endpoint"`
	Region    types.String `tfsdk:"region"`
}

// S3CredentialsDataSource returns the hitechcloud_s3_credentials data source.
func S3CredentialsDataSource() datasource.DataSource {
	return &common.SimpleDataSource[s3CredModel]{
		TypeSuffix: "_s3_credentials",
		Spec: schema.Schema{
			MarkdownDescription: "Reads the main S3 key pair of a storage service (`GET /service/{id}/s3/credentials`). The secret ends up in state.",
			Attributes: map[string]schema.Attribute{
				"service_id": reqStr("S3 storage service ID."),
				"id":         str("Same as `service_id`."),
				"access_key": str("Access key ID."),
				"secret_key": schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Secret access key."},
				"endpoint":   str("S3 endpoint."),
				"region":     str("Region."),
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *s3CredModel, diags *diag.Diagnostics) {
			creds, err := c.GetS3Credentials(ctx, m.ServiceID.ValueString())
			if err != nil {
				diags.AddError("Error reading S3 credentials", err.Error())
				return
			}
			m.ID = m.ServiceID
			m.AccessKey = common.StringOrNull(client.FirstString(creds, "access_key", "credentials.access_key", "keys.0.access_key"))
			m.SecretKey = common.StringOrNull(client.FirstString(creds, "secret_key", "credentials.secret_key", "keys.0.secret_key"))
			m.Endpoint = common.StringOrNull(client.FirstString(creds, "endpoint", "url"))
			m.Region = common.StringOrNull(client.FirstString(creds, "region"))
		},
	}
}

// ---------------------------------------------------------------------------
// hitechcloud_cloudns_zones / hitechcloud_cloudns_records
// ---------------------------------------------------------------------------

type cloudnsZonesModel struct {
	ServiceID types.String `tfsdk:"service_id"`
	ID        types.String `tfsdk:"id"`
	Zones     types.List   `tfsdk:"zones"`
}

// CloudnsZonesDataSource returns the hitechcloud_cloudns_zones data source.
func CloudnsZonesDataSource() datasource.DataSource {
	return &common.SimpleDataSource[cloudnsZonesModel]{
		TypeSuffix: "_cloudns_zones",
		Spec: schema.Schema{
			MarkdownDescription: "Lists the managed DNS (ClouDNS) zones of a DNS service (`GET /service/{id}/cloudns/zones`).",
			Attributes: map[string]schema.Attribute{
				"service_id": reqStr("DNS service ID."),
				"id":         str("Same as `service_id`."),
				"zones":      schema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "Zone names."},
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *cloudnsZonesModel, diags *diag.Diagnostics) {
			list, err := c.ListCloudnsZones(ctx, m.ServiceID.ValueString())
			if err != nil {
				diags.AddError("Error listing zones", err.Error())
				return
			}
			var zones []string
			for _, it := range list {
				if s, ok := it.(string); ok {
					zones = append(zones, s)
					continue
				}
				zones = append(zones, client.FirstString(it, "name", "zone", "domain"))
			}
			m.ID = m.ServiceID
			m.Zones = common.ListStrings(zones)
		},
	}
}

type cloudnsRecordsModel struct {
	ServiceID types.String    `tfsdk:"service_id"`
	Zone      types.String    `tfsdk:"zone"`
	ID        types.String    `tfsdk:"id"`
	Records   []cloudnsRecord `tfsdk:"records"`
}

type cloudnsRecord struct {
	ID       types.String `tfsdk:"id"`
	Type     types.String `tfsdk:"type"`
	Name     types.String `tfsdk:"name"`
	Content  types.String `tfsdk:"content"`
	TTL      types.String `tfsdk:"ttl"`
	Priority types.String `tfsdk:"priority"`
}

// CloudnsRecordsDataSource returns the hitechcloud_cloudns_records data source.
func CloudnsRecordsDataSource() datasource.DataSource {
	return &common.SimpleDataSource[cloudnsRecordsModel]{
		TypeSuffix: "_cloudns_records",
		Spec: schema.Schema{
			MarkdownDescription: "Lists the records of a managed DNS (ClouDNS) zone (`GET /service/{id}/cloudns/zone/{domain}/records`).",
			Attributes: map[string]schema.Attribute{
				"service_id": reqStr("DNS service ID."),
				"zone":       reqStr("Zone name."),
				"id":         str("`service_id/zone`."),
				"records": schema.ListNestedAttribute{
					Computed: true,
					NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
						"id": str("Record ID."), "type": str("Type."), "name": str("Host."), "content": str("Value."), "ttl": str("TTL."), "priority": str("Priority."),
					}},
					MarkdownDescription: "Records.",
				},
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *cloudnsRecordsModel, diags *diag.Diagnostics) {
			recs, err := c.ListCloudnsRecords(ctx, m.ServiceID.ValueString(), m.Zone.ValueString())
			if err != nil {
				diags.AddError("Error listing records", err.Error())
				return
			}
			m.ID = types.StringValue(client.FormatID(m.ServiceID.ValueString(), m.Zone.ValueString()))
			m.Records = []cloudnsRecord{}
			for _, r := range recs {
				m.Records = append(m.Records, cloudnsRecord{
					ID: types.StringValue(r.ID), Type: types.StringValue(r.Type), Name: types.StringValue(r.Name),
					Content: types.StringValue(r.Content), TTL: types.StringValue(r.TTL), Priority: types.StringValue(r.Priority),
				})
			}
		},
	}
}
