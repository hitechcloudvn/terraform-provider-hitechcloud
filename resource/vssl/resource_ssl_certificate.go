// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

// Package vssl implements SSL/TLS certificate ordering.
package vssl

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/common"
)

var (
	_ resource.Resource                = (*certResource)(nil)
	_ resource.ResourceWithConfigure   = (*certResource)(nil)
	_ resource.ResourceWithImportState = (*certResource)(nil)
)

// SSLCertificateResource returns the hitechcloud_ssl_certificate resource.
func SSLCertificateResource() resource.Resource { return &certResource{} }

type certResource struct{ client *client.Client }

type certModel struct {
	ID                types.String `tfsdk:"id"`
	ProductID         types.String `tfsdk:"product_id"`
	CSR               types.String `tfsdk:"csr"`
	Years             types.Int64  `tfsdk:"years"`
	ApproverEmail     types.String `tfsdk:"approver_email"`
	Software          types.String `tfsdk:"software"`
	Admin             types.String `tfsdk:"admin_contact_id"`
	Tech              types.String `tfsdk:"tech_contact_id"`
	Billing           types.String `tfsdk:"billing_contact_id"`
	Organization      types.Map    `tfsdk:"organization"`
	Data              types.Map    `tfsdk:"data"`
	PayMethod         types.String `tfsdk:"pay_method"`
	PayWithBalance    types.Bool   `tfsdk:"pay_with_balance"`
	CancelImmediately types.Bool   `tfsdk:"cancel_immediately"`
	CancelReason      types.String `tfsdk:"cancel_reason"`
	Domain            types.String `tfsdk:"domain"`
	Status            types.String `tfsdk:"status"`
	Type              types.String `tfsdk:"type"`
	Expires           types.String `tfsdk:"expires"`
	OrderNumber       types.String `tfsdk:"order_number"`
	InvoiceID         types.String `tfsdk:"invoice_id"`
	InvoicePaid       types.Bool   `tfsdk:"invoice_paid"`
}

func (r *certResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ssl_certificate"
}

func replaceIfKnown() planmodifier.String {
	return stringplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = !req.StateValue.IsNull() && !req.StateValue.IsUnknown()
		},
		"Replaced when changed after creation (ignored right after import).",
		"Replaced when changed after creation (ignored right after import).",
	)
}

func (r *certResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	ro := func(d string) schema.StringAttribute {
		return schema.StringAttribute{Computed: true, MarkdownDescription: d}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Orders an SSL/TLS certificate (`POST /certificate/order`) and tracks it with " +
			"`GET /certificate/{id}`. List purchasable certificates with `hitechcloud_ssl_products`; the issued " +
			"certificate can be read with the `hitechcloud_certificate` data source.\n\n" +
			"~> **Billing:** creating this resource places a **real, billable certificate order**. With " +
			"`pay_with_balance = true` the invoice is paid from the account balance at once. Try it on OTE first.\n\n" +
			"~> **Destroy:** certificates cannot be deleted or revoked through the User API. `terraform destroy` sends a " +
			"**cancellation request** for the certificate service (`POST /service/{id}/cancel`, end of period unless " +
			"`cancel_immediately = true`) and removes it from state. An issued certificate stays valid until it expires.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Certificate (service) ID. Import with this ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"product_id": schema.StringAttribute{Required: true, MarkdownDescription: "Certificate product ID (`hitechcloud_ssl_products`).", PlanModifiers: []planmodifier.String{replaceIfKnown()}},
			"csr":        schema.StringAttribute{Required: true, MarkdownDescription: "PEM certificate signing request (the API field is named `csr`).", PlanModifiers: []planmodifier.String{replaceIfKnown()}},
			"years": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(1),
				MarkdownDescription: "Validity in years (order time only).",
			},
			"approver_email":     schema.StringAttribute{Optional: true, MarkdownDescription: "Approver e-mail for domain validation (order time only)."},
			"software":           schema.StringAttribute{Optional: true, MarkdownDescription: "Server software ID (`GET /certificate/order/{product_id}/software`)."},
			"admin_contact_id":   schema.StringAttribute{Optional: true, MarkdownDescription: "Admin contact ID."},
			"tech_contact_id":    schema.StringAttribute{Optional: true, MarkdownDescription: "Tech contact ID."},
			"billing_contact_id": schema.StringAttribute{Optional: true, MarkdownDescription: "Billing contact ID."},
			"organization":       schema.MapAttribute{Optional: true, ElementType: types.StringType, MarkdownDescription: "Organization details for OV/EV certificates."},
			"data":               schema.MapAttribute{Optional: true, ElementType: types.StringType, MarkdownDescription: "Additional product-specific fields."},
			"pay_method":         schema.StringAttribute{Optional: true, MarkdownDescription: "Payment method ID (order time only)."},
			"pay_with_balance": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Pay the order invoice from the account balance (`POST /invoice/{id}/credit`). Defaults to `false`.",
			},
			"cancel_immediately": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "On destroy request immediate cancellation instead of end of period.",
			},
			"cancel_reason": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString("Cancelled by Terraform"),
				MarkdownDescription: "Reason sent with the cancellation request.",
			},
			"domain":  ro("Common name reported by the API."),
			"status":  ro("Certificate status."),
			"type":    ro("Certificate product / type."),
			"expires": ro("Expiry date."),
			"order_number": schema.StringAttribute{Computed: true, MarkdownDescription: "Order number.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"invoice_id": schema.StringAttribute{Computed: true, MarkdownDescription: "Invoice issued for the order.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"invoice_paid": schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the invoice was paid by this resource."},
		},
	}
}

func (r *certResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func strIf(body map[string]any, key string, v types.String) {
	if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		body[key] = v.ValueString()
	}
}

func (r *certResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan certModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := map[string]any{"years": fmt.Sprint(plan.Years.ValueInt64())}
	strIf(body, "product_id", plan.ProductID)
	strIf(body, "csr", plan.CSR)
	strIf(body, "approver_email", plan.ApproverEmail)
	strIf(body, "software", plan.Software)
	strIf(body, "admin", plan.Admin)
	strIf(body, "tech", plan.Tech)
	strIf(body, "billing", plan.Billing)
	strIf(body, "pay_method", plan.PayMethod)
	for key, m := range map[string]types.Map{"organization": plan.Organization, "data": plan.Data} {
		if v, d := common.StringsFromMap(ctx, m); len(v) > 0 {
			resp.Diagnostics.Append(d...)
			body[key] = v
		}
	}
	order, err := r.client.OrderCertificateJSON(ctx, body)
	if err != nil {
		resp.Diagnostics.AddError("Error ordering certificate", err.Error())
		return
	}
	id := order.FirstItemID()
	if id == "" {
		resp.Diagnostics.AddError("Order accepted without a certificate ID",
			fmt.Sprintf("Order %q was accepted but no ID was returned; import the certificate instead of re-applying.", order.OrderNumber))
		return
	}
	plan.ID = types.StringValue(id)
	plan.OrderNumber = common.StringOrNull(order.OrderNumber)
	plan.InvoiceID = common.StringOrNull(order.InvoiceID)
	plan.InvoicePaid = types.BoolValue(false)
	nullUnknown(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if plan.PayWithBalance.ValueBool() && order.InvoiceID != "" {
		if err := r.client.PayInvoiceWithCredit(ctx, order.InvoiceID); err != nil {
			resp.Diagnostics.AddWarning("Order invoice not paid", fmt.Sprintf("Invoice %s: %s", order.InvoiceID, err))
		} else {
			plan.InvoicePaid = types.BoolValue(true)
		}
	}
	r.refresh(ctx, &plan, true)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func nullUnknown(m *certModel) {
	for _, s := range []*types.String{&m.Domain, &m.Status, &m.Type, &m.Expires, &m.OrderNumber, &m.InvoiceID} {
		if s.IsUnknown() {
			*s = types.StringNull()
		}
	}
	if m.InvoicePaid.IsUnknown() {
		m.InvoicePaid = types.BoolValue(false)
	}
}

func (r *certResource) refresh(ctx context.Context, m *certModel, afterWrite bool) bool {
	cert, err := r.client.GetCertificate(ctx, m.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) && !afterWrite {
			return false
		}
		nullUnknown(m)
		return true
	}
	m.Domain = common.StringOrNull(cert.Domain)
	m.Status = common.StringOrNull(cert.Status)
	m.Type = common.StringOrNull(cert.Type)
	m.Expires = common.StringOrNull(cert.Expires)
	nullUnknown(m)
	if !afterWrite {
		switch strings.ToLower(cert.Status) {
		case "cancelled", "terminated", "revoked":
			return false
		}
	}
	return true
}

func (r *certResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state certModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.refresh(ctx, &state, false) {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update only stores order-time attributes; nothing is sent to the API.
func (r *certResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state certModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.ID, plan.OrderNumber, plan.InvoiceID, plan.InvoicePaid = state.ID, state.OrderNumber, state.InvoiceID, state.InvoicePaid
	r.refresh(ctx, &plan, true)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *certResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state certModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	immediate := "false"
	if state.CancelImmediately.ValueBool() {
		immediate = "true"
	}
	if err := r.client.CancelService(ctx, state.ID.ValueString(), immediate, state.CancelReason.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error requesting certificate cancellation", err.Error())
		return
	}
	resp.Diagnostics.AddWarning("Cancellation requested",
		fmt.Sprintf("A cancellation request for certificate %s was sent. The certificate is not revoked by the API.", state.ID.ValueString()))
}

func (r *certResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("years"), int64(1))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("pay_with_balance"), false)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cancel_immediately"), false)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("cancel_reason"), "Cancelled by Terraform")...)
}
