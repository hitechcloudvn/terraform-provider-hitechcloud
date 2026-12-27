// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

// Package vorder implements the resources that ORDER (and pay for) HiTechCloud
// services through the User API: the generic hitechcloud_service and the
// typed wrappers (cloud server, dedicated server, GPU server, S3 storage,
// hosting/e-mail, software licence). They share one implementation that
// follows the reseller modules (hitechcloud-reseller-php Provisioner):
//
//	POST /order/{product_id}         order (cycle, domain, custom, promocode, pay_method)
//	POST /invoice/{id}/credit        optional: pay the order from the account balance
//	POST /service/{id}/label|cycle   in-place updates
//	power / reinstall                detected from GET /service/{id}/methods
//	POST /service/{id}/cancel        destroy = cancellation request
package vorder

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/common"
)

// Kind describes one typed service resource.
type Kind struct {
	// TypeSuffix is appended to the provider type name, e.g. "_cloud_server".
	TypeSuffix string
	// Title is the human name used in documentation.
	Title string
	// Intro is the first documentation paragraph.
	Intro string
	// Power adds power_state.
	Power bool
	// Reinstall adds the reinstall attributes.
	Reinstall bool
	// S3 adds the S3 connection attributes.
	S3 bool
	// License adds the licence attributes.
	License bool
	// DomainRequired makes domain required.
	DomainRequired bool
}

// Kinds served by this package.
var (
	KindService = Kind{
		TypeSuffix: "_service",
		Title:      "service",
		Intro: "Orders **any** HiTechCloud product that can be bought through the User API " +
			"(`POST /order/{product_id}`) and manages its label and billing cycle. Use the typed " +
			"resources (`hitechcloud_cloud_server`, `hitechcloud_dedicated_server`, `hitechcloud_gpu_server`, " +
			"`hitechcloud_storage_service`, `hitechcloud_hosting`, `hitechcloud_license`) when you also want power, " +
			"reinstall, S3 or licence attributes; use this one for everything else (managed services, " +
			"network services, colocation, backup, ...).",
	}
	KindCloudServer = Kind{
		TypeSuffix: "_cloud_server", Title: "cloud server / VPS", Power: true, Reinstall: true,
		Intro: "Orders a HiTechCloud Cloud Server / Cloud VPS / VDS by product and manages its power state " +
			"and OS reinstall. Snapshots, backups, IPs, reverse DNS and firewall rules are managed with " +
			"`hitechcloud_pve_snapshot`, `hitechcloud_pve_backup`, `hitechcloud_service_ip`, `hitechcloud_rdns`, " +
			"`hitechcloud_vm_firewall_rule` and friends, referencing this resource's `id`.",
	}
	KindDedicated = Kind{
		TypeSuffix: "_dedicated_server", Title: "dedicated server", Power: true, Reinstall: true,
		Intro: "Orders a HiTechCloud dedicated / bare-metal server (or colocation) by product and manages " +
			"its power state and OS reinstall where the provisioning module supports it.",
	}
	KindGPU = Kind{
		TypeSuffix: "_gpu_server", Title: "GPU server", Power: true,
		Intro: "Orders a HiTechCloud Cloud GPU server by product and manages its power state. " +
			"AI Factory instances, volumes and clusters are managed with the `hitechcloud_ai_*` resources.",
	}
	KindStorage = Kind{
		TypeSuffix: "_storage_service", Title: "S3 storage service", S3: true,
		Intro: "Orders a HiTechCloud S3 object storage service by product and exposes its S3 endpoint. " +
			"Buckets, sub-users and the access key are managed with `hitechcloud_s3_bucket`, " +
			"`hitechcloud_s3_subuser` and `hitechcloud_s3_access_key`.",
	}
	KindHosting = Kind{
		TypeSuffix: "_hosting", Title: "web hosting / e-mail service", DomainRequired: true,
		Intro: "Orders a HiTechCloud web hosting or e-mail hosting package for a domain.",
	}
	KindLicense = Kind{
		TypeSuffix: "_license", Title: "software licence", License: true,
		Intro: "Orders a HiTechCloud software licence (cPanel, Plesk, CloudLinux, Windows, ...) by product " +
			"and exposes the licence record and key when the licence module returns them.",
	}
)

// AllKinds lists every kind, for registration.
var AllKinds = []Kind{KindService, KindCloudServer, KindDedicated, KindGPU, KindStorage, KindHosting, KindLicense}

// Factories returns one resource factory per kind.
func Factories() []func() resource.Resource {
	out := make([]func() resource.Resource, 0, len(AllKinds))
	for _, k := range AllKinds {
		kind := k
		out = append(out, func() resource.Resource { return &serviceResource{kind: kind} })
	}
	return out
}

var (
	_ resource.Resource                = (*serviceResource)(nil)
	_ resource.ResourceWithConfigure   = (*serviceResource)(nil)
	_ resource.ResourceWithImportState = (*serviceResource)(nil)
)

type serviceResource struct {
	kind   Kind
	client *client.Client
}

// coreModel holds the attributes shared by every kind.
type coreModel struct {
	ID                types.String `tfsdk:"id"`
	ProductID         types.String `tfsdk:"product_id"`
	Cycle             types.String `tfsdk:"cycle"`
	Domain            types.String `tfsdk:"domain"`
	Custom            types.Map    `tfsdk:"custom"`
	Promocode         types.String `tfsdk:"promocode"`
	PayMethod         types.String `tfsdk:"pay_method"`
	PayWithBalance    types.Bool   `tfsdk:"pay_with_balance"`
	WaitForActive     types.Bool   `tfsdk:"wait_for_active"`
	ActiveTimeout     types.String `tfsdk:"active_timeout"`
	Label             types.String `tfsdk:"label"`
	CancelImmediately types.Bool   `tfsdk:"cancel_immediately"`
	CancelReason      types.String `tfsdk:"cancel_reason"`

	Status       types.String `tfsdk:"status"`
	Name         types.String `tfsdk:"name"`
	Category     types.String `tfsdk:"category"`
	BillingCycle types.String `tfsdk:"billing_cycle"`
	NextDue      types.String `tfsdk:"next_due"`
	Total        types.String `tfsdk:"total"`
	OrderNumber  types.String `tfsdk:"order_number"`
	InvoiceID    types.String `tfsdk:"invoice_id"`
	InvoicePaid  types.Bool   `tfsdk:"invoice_paid"`
	Methods      types.List   `tfsdk:"methods"`
}

type powerFields struct {
	PowerState  types.String `tfsdk:"power_state"`
	PowerDriver types.String `tfsdk:"power_driver"`
}

type reinstallFields struct {
	ReinstallTemplate types.String `tfsdk:"reinstall_template"`
	ReinstallPassword types.String `tfsdk:"reinstall_root_password"`
	ReinstallTrigger  types.String `tfsdk:"reinstall_trigger"`
}

type s3Fields struct {
	S3Endpoint  types.String `tfsdk:"s3_endpoint"`
	S3Region    types.String `tfsdk:"s3_region"`
	S3PathStyle types.Bool   `tfsdk:"s3_path_style"`
}

type licenseFields struct {
	LicenseDetails types.Map    `tfsdk:"license_details"`
	LicenseKey     types.String `tfsdk:"license_key"`
}

// serviceModel is the in-memory union of every kind; only the sections of
// the current kind are read from / written to Terraform.
type serviceModel struct {
	coreModel
	powerFields
	reinstallFields
	s3Fields
	licenseFields
}

type getter interface {
	Get(ctx context.Context, target any) diag.Diagnostics
}

type setter interface {
	Set(ctx context.Context, val any) diag.Diagnostics
}

func (r *serviceResource) load(ctx context.Context, g getter) (*serviceModel, diag.Diagnostics) {
	m := &serviceModel{}
	var d diag.Diagnostics
	k := r.kind
	switch {
	case k.Power && k.Reinstall:
		var t struct {
			coreModel
			powerFields
			reinstallFields
		}
		d = g.Get(ctx, &t)
		m.coreModel, m.powerFields, m.reinstallFields = t.coreModel, t.powerFields, t.reinstallFields
	case k.Power:
		var t struct {
			coreModel
			powerFields
		}
		d = g.Get(ctx, &t)
		m.coreModel, m.powerFields = t.coreModel, t.powerFields
	case k.S3:
		var t struct {
			coreModel
			s3Fields
		}
		d = g.Get(ctx, &t)
		m.coreModel, m.s3Fields = t.coreModel, t.s3Fields
	case k.License:
		var t struct {
			coreModel
			licenseFields
		}
		d = g.Get(ctx, &t)
		m.coreModel, m.licenseFields = t.coreModel, t.licenseFields
	default:
		d = g.Get(ctx, &m.coreModel)
	}
	return m, d
}

func (r *serviceResource) save(ctx context.Context, s setter, m *serviceModel) diag.Diagnostics {
	fillUnknown(m)
	k := r.kind
	switch {
	case k.Power && k.Reinstall:
		return s.Set(ctx, struct {
			coreModel
			powerFields
			reinstallFields
		}{m.coreModel, m.powerFields, m.reinstallFields})
	case k.Power:
		return s.Set(ctx, struct {
			coreModel
			powerFields
		}{m.coreModel, m.powerFields})
	case k.S3:
		return s.Set(ctx, struct {
			coreModel
			s3Fields
		}{m.coreModel, m.s3Fields})
	case k.License:
		return s.Set(ctx, struct {
			coreModel
			licenseFields
		}{m.coreModel, m.licenseFields})
	}
	return s.Set(ctx, m.coreModel)
}

func (r *serviceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + r.kind.TypeSuffix
}

// requiresReplaceIfKnown forces replacement only when the prior state holds a
// value. After `terraform import` the order parameters are unknown to the API
// (HostBill does not return them), so the first plan must adopt the
// configuration instead of re-ordering (and paying for) the service.
func requiresReplaceIfKnown() planmodifier.String {
	return stringplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = !req.StateValue.IsNull() && !req.StateValue.IsUnknown()
		},
		"Replaced when changed after creation (ignored right after import).",
		"Replaced when changed after creation (ignored right after import).",
	)
}

func mapRequiresReplaceIfKnown() planmodifier.Map {
	return mapplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.MapRequest, resp *mapplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = !req.StateValue.IsNull() && !req.StateValue.IsUnknown()
		},
		"Replaced when changed after creation (ignored right after import).",
		"Replaced when changed after creation (ignored right after import).",
	)
}

const moneyWarning = "~> **Billing:** creating this resource places a **real, billable order** on your " +
	"HiTechCloud account (an invoice is issued; with `pay_with_balance = true` it is paid from your account " +
	"balance immediately). Try it first against the OTE sandbox (`ote = true` in the provider block), where " +
	"every write is simulated and nothing is charged.\n\n" +
	"~> **Destroy:** the User API cannot delete a service. `terraform destroy` sends a **cancellation request** " +
	"(`POST /service/{id}/cancel`) – at the end of the billing period by default, or immediately with " +
	"`cancel_immediately = true` – and removes the resource from state. The cancellation is processed by " +
	"HiTechCloud; already paid periods are not refunded automatically and there is no API to undo a " +
	"cancellation (contact support)."

func (r *serviceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	k := r.kind
	attrs := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Service ID (`items[0].id` of the order). Import with this ID.",
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"product_id": schema.StringAttribute{
			Required: true,
			MarkdownDescription: "Product ID to order (see the `hitechcloud_products`, `hitechcloud_product` and " +
				"`hitechcloud_product_config` data sources). Changing it orders a new service.",
			PlanModifiers: []planmodifier.String{requiresReplaceIfKnown()},
		},
		"cycle": schema.StringAttribute{
			Optional: true,
			MarkdownDescription: "Billing cycle symbol accepted by the product (`m` monthly, `q` quarterly, `s` " +
				"semi-annually, `a` annually, `b` biennially, `t` triennially, ...; see `hitechcloud_product_config`). " +
				"Changing it later calls `POST /service/{id}/cycle` in place.",
		},
		"domain": schema.StringAttribute{
			Optional:            !k.DomainRequired,
			Required:            k.DomainRequired,
			MarkdownDescription: "Domain or hostname sent with the order. Changing it orders a new service.",
			PlanModifiers:       []planmodifier.String{requiresReplaceIfKnown()},
		},
		"custom": schema.MapAttribute{
			Optional:    true,
			ElementType: types.StringType,
			MarkdownDescription: "Configurable options sent as `custom` with the order (option ID => value, see " +
				"`hitechcloud_product_config`). Changing them orders a new service; use the portal or " +
				"`POST /service/{id}/upgrade` for upgrades.",
			PlanModifiers: []planmodifier.Map{mapRequiresReplaceIfKnown()},
		},
		"promocode": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Promotion code applied to the order (order time only).",
			PlanModifiers:       []planmodifier.String{requiresReplaceIfKnown()},
		},
		"pay_method": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Payment method ID for the order invoice (see `hitechcloud_payment_methods`). Order time only.",
		},
		"pay_with_balance": schema.BoolAttribute{
			Optional: true,
			Computed: true,
			Default:  booldefault.StaticBool(false),
			MarkdownDescription: "Pay the order invoice from the account balance right after ordering " +
				"(`POST /invoice/{id}/credit`). Defaults to `false`: the invoice stays unpaid and the service " +
				"is activated only after you pay it. A failed payment (insufficient balance) is reported as a warning.",
		},
		"wait_for_active": schema.BoolAttribute{
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
			MarkdownDescription: "Wait until the service status is `Active` after ordering (only meaningful with a paid invoice).",
		},
		"active_timeout": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString("30m"),
			MarkdownDescription: "Maximum time to wait for `Active` when `wait_for_active = true` (Go duration). Defaults to `30m`.",
		},
		"label": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Display label (`POST /service/{id}/label`).",
		},
		"cancel_immediately": schema.BoolAttribute{
			Optional: true,
			Computed: true,
			Default:  booldefault.StaticBool(false),
			MarkdownDescription: "On destroy, request immediate termination (`immediate=true`) instead of " +
				"cancellation at the end of the billing period. Defaults to `false`.",
		},
		"cancel_reason": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString("Cancelled by Terraform"),
			MarkdownDescription: "Reason sent with the cancellation request on destroy.",
		},
		"status":        computedString("Service status (`Pending`, `Active`, `Suspended`, ...)."),
		"name":          computedString("Product name."),
		"category":      computedString("Product category."),
		"billing_cycle": computedString("Billing cycle reported by the API."),
		"next_due":      computedString("Next due date."),
		"total":         computedString("Recurring amount."),
		"order_number": schema.StringAttribute{
			Computed: true, MarkdownDescription: "Order number returned when the service was ordered.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"invoice_id": schema.StringAttribute{
			Computed: true, MarkdownDescription: "Invoice issued for the order.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"invoice_paid": schema.BoolAttribute{
			Computed: true, MarkdownDescription: "Whether the order invoice was paid from the balance by this resource.",
		},
		"methods": schema.ListAttribute{
			Computed: true, ElementType: types.StringType,
			MarkdownDescription: "Routes the service supports (`GET /service/{id}/methods`), e.g. `POST /service/@id/htcpve/power`.",
		},
	}
	if k.Power {
		attrs["power_state"] = schema.StringAttribute{
			Optional: true,
			MarkdownDescription: "Desired power state: `running` or `stopped`. Leave unset to not manage power. " +
				"Applied through the power route of the service's provisioning module (htcpve, poweron/poweroff, " +
				"htcvz, fibacloud or per-VM start/stop), detected from `GET /service/{id}/methods`.",
			Validators: []validator.String{stringvalidator.OneOf(client.PowerRunning, client.PowerStopped)},
		}
		attrs["power_driver"] = computedString("Power route family detected from the service methods (`htcpve`, `basic`, `htcvz`, `fibacloud`, `vms`) or empty when the service has no power route.")
	}
	if k.Reinstall {
		attrs["reinstall_template"] = schema.StringAttribute{
			Optional: true,
			MarkdownDescription: "OS template / profile ID for `POST /service/{id}/reinstall` (see `GET /service/{id}/reinstall/templates`). " +
				"Not used at order time (pass the OS in `custom`). Changing it after creation **reinstalls the server and wipes its disk**.",
		}
		attrs["reinstall_root_password"] = schema.StringAttribute{
			Optional: true, Sensitive: true,
			MarkdownDescription: "Root password sent with a reinstall.",
		}
		attrs["reinstall_trigger"] = schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Any value; changing it reinstalls the server with `reinstall_template` (**destroys data**).",
		}
	}
	if k.S3 {
		attrs["s3_endpoint"] = computedString("S3 endpoint URL (`GET /service/{id}/s3`).")
		attrs["s3_region"] = computedString("S3 region.")
		attrs["s3_path_style"] = schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether path-style addressing is required."}
	}
	if k.License {
		attrs["license_details"] = schema.MapAttribute{
			Computed: true, ElementType: types.StringType,
			MarkdownDescription: "Flat licence record (`licensing/details` or `openproviderlicenses/details`).",
		}
		attrs["license_key"] = schema.StringAttribute{
			Computed: true, Sensitive: true,
			MarkdownDescription: "Licence key when the licence module returns one.",
		}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: k.Intro + "\n\n" + moneyWarning,
		Attributes:          attrs,
	}
}

func computedString(desc string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, MarkdownDescription: desc}
}

func (r *serviceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	cli, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	r.client = cli
}

func (r *serviceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	plan, d := r.load(ctx, req.Plan)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]any{}
	setIf(body, "cycle", plan.Cycle)
	setIf(body, "domain", plan.Domain)
	setIf(body, "promocode", plan.Promocode)
	setIf(body, "pay_method", plan.PayMethod)
	if !plan.Custom.IsNull() && !plan.Custom.IsUnknown() {
		custom, d := common.StringsFromMap(ctx, plan.Custom)
		resp.Diagnostics.Append(d...)
		if len(custom) > 0 {
			body["custom"] = custom
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	order, err := r.client.OrderProduct(ctx, plan.ProductID.ValueString(), body)
	if err != nil {
		resp.Diagnostics.AddError("Error ordering "+r.kind.Title, err.Error())
		return
	}
	id := order.FirstItemID()
	if id == "" {
		resp.Diagnostics.AddError("Order accepted without a service ID",
			fmt.Sprintf("Order %q (invoice %q) was accepted but the API returned no service ID. Check the order on "+
				"my.hitechcloud.vn and import the service with `terraform import` instead of re-applying (re-applying orders again).",
				order.OrderNumber, order.InvoiceID))
		return
	}

	// Persist the ID immediately: from here on every failure is a warning so
	// the paid order is never tainted and re-ordered.
	plan.ID = types.StringValue(id)
	plan.OrderNumber = common.StringOrNull(order.OrderNumber)
	plan.InvoiceID = common.StringOrNull(order.InvoiceID)
	plan.InvoicePaid = types.BoolValue(false)
	resp.Diagnostics.Append(r.save(ctx, &resp.State, plan)...)

	if plan.PayWithBalance.ValueBool() && order.InvoiceID != "" {
		if err := r.client.PayInvoiceWithCredit(ctx, order.InvoiceID); err != nil {
			resp.Diagnostics.AddWarning("Order invoice not paid",
				fmt.Sprintf("Invoice %s could not be paid from the account balance: %s. Top up the balance and pay it on "+
					"my.hitechcloud.vn, otherwise service %s is not activated.", order.InvoiceID, err, id))
		} else {
			plan.InvoicePaid = types.BoolValue(true)
		}
	}

	if plan.WaitForActive.ValueBool() {
		if err := r.waitActive(ctx, id, plan.ActiveTimeout.ValueString()); err != nil {
			resp.Diagnostics.AddWarning("Service not active yet", err.Error())
		}
	}

	if v := plan.Label.ValueString(); v != "" {
		if err := r.client.ChangeServiceLabel(ctx, id, v); err != nil {
			resp.Diagnostics.AddWarning("Label not set", err.Error())
		}
	}

	resp.Diagnostics.Append(r.applyPower(ctx, plan, true)...)
	r.refresh(ctx, plan, &resp.Diagnostics, true)
	resp.Diagnostics.Append(r.save(ctx, &resp.State, plan)...)
}

func (r *serviceResource) waitActive(ctx context.Context, id, timeout string) error {
	d, err := time.ParseDuration(timeout)
	if err != nil || d <= 0 {
		d = 30 * time.Minute
	}
	deadline := time.Now().Add(d)
	for {
		svc, err := r.client.GetService(ctx, id)
		if err == nil && strings.EqualFold(svc.Status, "Active") {
			return nil
		}
		if time.Now().After(deadline) {
			status := ""
			if svc != nil {
				status = svc.Status
			}
			return fmt.Errorf("service %s is %q after %s; it is activated once its invoice is paid", id, status, d)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
}

// applyPower drives the power state when the user manages it.
func (r *serviceResource) applyPower(ctx context.Context, plan *serviceModel, warnOnly bool) diag.Diagnostics {
	var diags diag.Diagnostics
	if !r.kind.Power || plan.PowerState.IsNull() || plan.PowerState.IsUnknown() || plan.PowerState.ValueString() == "" {
		return diags
	}
	report := func(summary, detail string) {
		if warnOnly {
			diags.AddWarning(summary, detail)
		} else {
			diags.AddError(summary, detail)
		}
	}
	id := plan.ID.ValueString()
	routes, err := r.client.ServiceRoutes(ctx, id)
	if err != nil {
		report("Cannot read service methods", err.Error())
		return diags
	}
	driver := client.DetectPowerDriver(routes)
	if driver == "" {
		report("Power control not available",
			fmt.Sprintf("Service %s exposes no power route in the User API (yet: a pending service gets its routes once active).", id))
		return diags
	}
	want := plan.PowerState.ValueString()
	current, err := r.client.GetPowerState(ctx, id, driver)
	if err == nil && current == want {
		return diags
	}
	if err := r.client.SetPowerState(ctx, id, driver, want); err != nil {
		report("Error changing power state", err.Error())
	}
	return diags
}

// refresh reads the service back into the model.
func (r *serviceResource) refresh(ctx context.Context, m *serviceModel, diags *diag.Diagnostics, afterWrite bool) bool {
	id := m.ID.ValueString()
	svc, err := r.client.GetService(ctx, id)
	if err != nil {
		if client.IsNotFound(err) && !afterWrite {
			return false
		}
		diags.AddWarning("Error reading service", err.Error())
		fillUnknown(m)
		return true
	}
	m.Status = common.StringOrNull(svc.Status)
	m.Name = common.StringOrNull(svc.Name)
	m.Category = common.StringOrNull(svc.Group)
	m.BillingCycle = common.StringOrNull(svc.Cycle)
	m.NextDue = common.StringOrNull(svc.NextDue)
	m.Total = common.StringOrNull(svc.Amount)
	if !afterWrite && isGone(svc.Status) {
		return false
	}
	// Only managed (configured) labels are tracked; order parameters such as
	// domain are never overwritten from the API (they force replacement).
	if !m.Label.IsNull() && !m.Label.IsUnknown() {
		m.Label = types.StringValue(svc.Label)
	}

	routes, err := r.client.ServiceRoutes(ctx, id)
	if err != nil {
		routes = map[string]bool{}
	}
	m.Methods = common.ListStrings(client.SortedRoutes(routes))
	driver := client.DetectPowerDriver(routes)
	m.PowerDriver = types.StringValue(driver)
	if r.kind.Power && !m.PowerState.IsNull() && driver != "" {
		if st, err := r.client.GetPowerState(ctx, id, driver); err == nil && st != "" {
			m.PowerState = types.StringValue(st)
		}
	}
	if !r.kind.Power {
		m.PowerState = types.StringNull()
	}
	if r.kind.S3 && routes["GET /service/@id/s3"] {
		if info, err := r.client.GetS3ConnectionInfo(ctx, id); err == nil {
			m.S3Endpoint = common.StringOrNull(client.FirstString(info, "endpoint", "url", "host"))
			m.S3Region = common.StringOrNull(client.FirstString(info, "region"))
			m.S3PathStyle = types.BoolValue(client.FirstBool(info, "path_style", "pathstyle", "use_path_style"))
		}
	}
	if r.kind.License {
		if det, err := r.client.GetLicenseDetails(ctx, id, routes); err == nil {
			m.LicenseDetails = common.MapStrings(client.StringMap(det))
		}
		if key, err := r.client.GetLicenseKey(ctx, id, routes); err == nil {
			m.LicenseKey = common.StringOrNull(key)
		}
	}
	fillUnknown(m)
	return true
}

func isGone(status string) bool {
	switch strings.ToLower(status) {
	case "cancelled", "canceled", "terminated", "fraud", "deleted":
		return true
	}
	return false
}

// fillUnknown replaces unknown computed values with nulls before saving.
func fillUnknown(m *serviceModel) {
	for _, s := range []*types.String{&m.Status, &m.Name, &m.Category, &m.BillingCycle, &m.NextDue, &m.Total,
		&m.OrderNumber, &m.InvoiceID, &m.PowerDriver, &m.S3Endpoint, &m.S3Region, &m.LicenseKey,
		&m.PowerState, &m.ReinstallTemplate, &m.ReinstallPassword, &m.ReinstallTrigger} {
		if s.IsUnknown() {
			*s = types.StringNull()
		}
	}
	if m.InvoicePaid.IsUnknown() {
		m.InvoicePaid = types.BoolValue(false)
	}
	if m.S3PathStyle.IsUnknown() {
		m.S3PathStyle = types.BoolNull()
	}
	if m.Methods.IsUnknown() {
		m.Methods = types.ListNull(types.StringType)
	}
	if m.LicenseDetails.IsUnknown() {
		m.LicenseDetails = types.MapNull(types.StringType)
	}
}

func setIf(body map[string]any, key string, v types.String) {
	if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		body[key] = v.ValueString()
	}
}

func (r *serviceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	state, d := r.load(ctx, req.State)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.refresh(ctx, state, &resp.Diagnostics, false) {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(r.save(ctx, &resp.State, state)...)
}

func (r *serviceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan, d := r.load(ctx, req.Plan)
	resp.Diagnostics.Append(d...)
	state, d := r.load(ctx, req.State)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.ID.ValueString()
	plan.ID = state.ID
	plan.OrderNumber = state.OrderNumber
	plan.InvoiceID = state.InvoiceID
	plan.InvoicePaid = state.InvoicePaid

	if !plan.Label.IsNull() && !plan.Label.IsUnknown() && !plan.Label.Equal(state.Label) {
		if err := r.client.ChangeServiceLabel(ctx, id, plan.Label.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error updating label", err.Error())
			return
		}
	}
	if !plan.Cycle.Equal(state.Cycle) && plan.Cycle.ValueString() != "" && !state.Cycle.IsNull() {
		if err := r.client.ChangeServiceBillingCycle(ctx, id, plan.Cycle.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error changing billing cycle", err.Error())
			return
		}
	}
	if r.kind.Reinstall && wantsReinstall(plan, state) {
		routes, err := r.client.ServiceRoutes(ctx, id)
		if err != nil {
			resp.Diagnostics.AddError("Cannot read service methods", err.Error())
			return
		}
		if !routes["POST /service/@id/reinstall"] {
			resp.Diagnostics.AddError("Reinstall not available",
				fmt.Sprintf("Service %s does not expose POST /service/{id}/reinstall in the User API.", id))
			return
		}
		params := map[string]string{"profile": plan.ReinstallTemplate.ValueString(), "template": plan.ReinstallTemplate.ValueString()}
		if pw := plan.ReinstallPassword.ValueString(); pw != "" {
			params["rootpassword"] = pw
		}
		if _, err := r.client.ReinstallServer(ctx, id, params); err != nil {
			resp.Diagnostics.AddError("Error reinstalling server", err.Error())
			return
		}
	}
	resp.Diagnostics.Append(r.applyPower(ctx, plan, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.refresh(ctx, plan, &resp.Diagnostics, true)
	resp.Diagnostics.Append(r.save(ctx, &resp.State, plan)...)
}

// wantsReinstall reports whether an update must reinstall the server: a
// template is configured and either the template or the trigger changed
// after creation (setting them for the first time does not reinstall).
func wantsReinstall(plan, state *serviceModel) bool {
	if plan.ReinstallTemplate.ValueString() == "" {
		return false
	}
	templateChanged := !state.ReinstallTemplate.IsNull() && !plan.ReinstallTemplate.Equal(state.ReinstallTemplate)
	triggerChanged := !state.ReinstallTrigger.IsNull() && !plan.ReinstallTrigger.Equal(state.ReinstallTrigger)
	return templateChanged || triggerChanged
}

func (r *serviceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	state, d := r.load(ctx, req.State)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	immediate := "false"
	if state.CancelImmediately.ValueBool() {
		immediate = "true"
	}
	reason := state.CancelReason.ValueString()
	if reason == "" {
		reason = "Cancelled by Terraform"
	}
	if err := r.client.CancelService(ctx, state.ID.ValueString(), immediate, reason); err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Error requesting service cancellation", err.Error())
		return
	}
	when := "at the end of the billing period"
	if immediate == "true" {
		when = "immediately"
	}
	resp.Diagnostics.AddWarning("Cancellation requested",
		fmt.Sprintf("A cancellation request for service %s (%s) was sent; HiTechCloud processes it %s. "+
			"The service is not deleted by the API and there is no API to undo the request.", state.ID.ValueString(), r.kind.Title, when))
}

func (r *serviceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("pay_with_balance"), false)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("wait_for_active"), false)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("active_timeout"), "30m")...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cancel_immediately"), false)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cancel_reason"), "Cancelled by Terraform")...)
}
