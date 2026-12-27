// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vdomain

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/common"
)

var (
	_ resource.Resource                = (*domainResource)(nil)
	_ resource.ResourceWithConfigure   = (*domainResource)(nil)
	_ resource.ResourceWithImportState = (*domainResource)(nil)
)

// DomainResource returns the hitechcloud_domain resource.
func DomainResource() resource.Resource {
	return &domainResource{}
}

type domainResource struct {
	client *client.Client
}

type domainOrderModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Action         types.String `tfsdk:"action"`
	Years          types.Int64  `tfsdk:"years"`
	TLDID          types.String `tfsdk:"tld_id"`
	EPPCode        types.String `tfsdk:"epp_code"`
	Registrant     types.String `tfsdk:"registrant_contact_id"`
	Admin          types.String `tfsdk:"admin_contact_id"`
	Tech           types.String `tfsdk:"tech_contact_id"`
	Billing        types.String `tfsdk:"billing_contact_id"`
	Data           types.Map    `tfsdk:"data"`
	PayMethod      types.String `tfsdk:"pay_method"`
	PayWithBalance types.Bool   `tfsdk:"pay_with_balance"`
	Nameservers    types.List   `tfsdk:"nameservers"`
	RegistrarLock  types.Bool   `tfsdk:"registrar_lock"`
	Autorenew      types.Bool   `tfsdk:"autorenew"`
	IDProtection   types.Bool   `tfsdk:"id_protection"`

	Status      types.String `tfsdk:"status"`
	Expires     types.String `tfsdk:"expires"`
	OrderNumber types.String `tfsdk:"order_number"`
	InvoiceID   types.String `tfsdk:"invoice_id"`
	InvoicePaid types.Bool   `tfsdk:"invoice_paid"`
}

func (r *domainResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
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

func (r *domainResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Registers a domain or transfers it to HiTechCloud (`POST /domain/order`) and manages its " +
			"nameservers (`PUT /domain/{id}/ns`), registrar lock (`PUT /domain/{id}/reglock`), auto-renew " +
			"(`PUT /domain/{id}/autorenew`) and ID protection (`PUT /domain/{id}/idprotection`). DNS records hosted by " +
			"HiTechCloud are managed with `hitechcloud_domain_dns_record`; contacts with `hitechcloud_domain_contact_info`.\n\n" +
			"~> **Billing:** creating this resource places a **real, billable domain order** (registration or transfer " +
			"fee). With `pay_with_balance = true` the invoice is paid from the account balance at once. Try it against " +
			"the OTE sandbox first (`ote = true`).\n\n" +
			"~> **Destroy:** domain names cannot be deleted or refunded through the User API. `terraform destroy` " +
			"**turns auto-renew off** (so the domain lapses at `expires`) and removes the resource from state; the " +
			"domain stays registered to you until it expires. Set `autorenew = true` again on a new resource " +
			"(import) to keep it.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Domain ID. Import with this ID or with the domain name.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Fully qualified domain name, e.g. `example.vn`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"action": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("register"),
				MarkdownDescription: "`register` (default) or `transfer`. Order time only.",
				Validators:          []validator.String{stringvalidator.OneOf("register", "transfer")},
				PlanModifiers:       []planmodifier.String{replaceIfKnown()},
			},
			"years": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1),
				MarkdownDescription: "Registration / transfer period in years (order time only; later changes are ignored, renew in the portal or with `hitechcloud_willexpired`).",
			},
			"tld_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "TLD ID. Looked up with `POST /domain/lookup` when omitted.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"epp_code": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "EPP / auth code, required for most transfers. Order time only.",
			},
			"registrant_contact_id": schema.StringAttribute{Optional: true, MarkdownDescription: "Contact ID for the registrant (see `hitechcloud_contact`). Order time only."},
			"admin_contact_id":      schema.StringAttribute{Optional: true, MarkdownDescription: "Contact ID for the admin contact. Order time only."},
			"tech_contact_id":       schema.StringAttribute{Optional: true, MarkdownDescription: "Contact ID for the tech contact. Order time only."},
			"billing_contact_id":    schema.StringAttribute{Optional: true, MarkdownDescription: "Contact ID for the billing contact. Order time only."},
			"data": schema.MapAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Additional registry fields required by some TLDs (see `GET /domain/order/{tld_id}/form`). Order time only.",
				PlanModifiers:       []planmodifier.Map{mapplanmodifier.UseStateForUnknown()},
			},
			"pay_method": schema.StringAttribute{Optional: true, MarkdownDescription: "Payment method ID for the order invoice. Order time only."},
			"pay_with_balance": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Pay the order invoice from the account balance right after ordering (`POST /invoice/{id}/credit`). Defaults to `false`.",
			},
			"nameservers": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "2–4 nameservers. Sent with the order and kept in sync afterwards. Defaults to the registry/HiTechCloud defaults.",
				Validators:          []validator.List{listvalidator.SizeBetween(2, 13)},
				PlanModifiers:       []planmodifier.List{listplanmodifier.UseStateForUnknown()},
			},
			"registrar_lock": schema.BoolAttribute{
				Optional: true, Computed: true,
				MarkdownDescription: "Registrar (transfer) lock. Leave unset to not manage it.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"autorenew": schema.BoolAttribute{
				Optional: true, Computed: true,
				MarkdownDescription: "Automatic renewal. Leave unset to not manage it.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"id_protection": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "WHOIS ID protection. Write-only: the API has no read endpoint, the configured value is applied on change.",
			},
			"status":  schema.StringAttribute{Computed: true, MarkdownDescription: "Domain status (`Pending Registration`, `Active`, ...)."},
			"expires": schema.StringAttribute{Computed: true, MarkdownDescription: "Expiry date."},
			"order_number": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Order number.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"invoice_id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Invoice issued for the order.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"invoice_paid": schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the order invoice was paid from the balance by this resource."},
		},
	}
}

func (r *domainResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *domainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan domainOrderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	name := strings.ToLower(strings.TrimSpace(plan.Name.ValueString()))

	body := map[string]any{
		"name":   name,
		"years":  fmt.Sprint(plan.Years.ValueInt64()),
		"action": plan.Action.ValueString(),
	}
	tldID := plan.TLDID.ValueString()
	if plan.TLDID.IsUnknown() || tldID == "" {
		if raw, err := r.lookup(ctx, name); err == nil {
			tldID = client.FirstString(raw, "periods.0.id", "tld_id", "tld.id")
			if tldID == "" {
				for _, p := range client.ExtractList(client.First(raw, "periods")) {
					if id := client.FirstString(p, "id", "tld_id"); id != "" && id != "0" {
						tldID = id
						break
					}
				}
			}
			if plan.Action.ValueString() == "register" {
				if avail, ok := raw["available"].(bool); ok && !avail {
					resp.Diagnostics.AddError("Domain not available", fmt.Sprintf("%s is not available for registration.", name))
					return
				}
			}
		}
	}
	if tldID != "" {
		body["tld_id"] = tldID
	}
	strIf(body, "epp", plan.EPPCode)
	strIf(body, "registrant", plan.Registrant)
	strIf(body, "admin", plan.Admin)
	strIf(body, "tech", plan.Tech)
	strIf(body, "billing", plan.Billing)
	strIf(body, "pay_method", plan.PayMethod)
	ns, d := common.StringsFromList(ctx, plan.Nameservers)
	resp.Diagnostics.Append(d...)
	if len(ns) >= 2 {
		if len(ns) > 4 {
			ns = ns[:4]
		}
		body["nameservers"] = ns
	}
	if !plan.Data.IsNull() && !plan.Data.IsUnknown() {
		data, d := common.StringsFromMap(ctx, plan.Data)
		resp.Diagnostics.Append(d...)
		if len(data) > 0 {
			body["data"] = data
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	order, err := r.client.OrderDomainJSON(ctx, body)
	if err != nil {
		resp.Diagnostics.AddError("Error ordering domain", err.Error())
		return
	}
	id := order.FirstItemID()
	if id == "" {
		if dom, err := r.client.GetDomainByName(ctx, name); err == nil && dom.ID != "" {
			id = dom.ID
		}
	}
	if id == "" {
		resp.Diagnostics.AddError("Order accepted without a domain ID",
			fmt.Sprintf("Order %q was accepted but no domain ID was returned. Import the domain with `terraform import` instead of re-applying.", order.OrderNumber))
		return
	}
	plan.ID = types.StringValue(id)
	plan.TLDID = common.StringOrNull(tldID)
	plan.OrderNumber = common.StringOrNull(order.OrderNumber)
	plan.InvoiceID = common.StringOrNull(order.InvoiceID)
	plan.InvoicePaid = types.BoolValue(false)
	r.nullUnknown(&plan)
	// Persist immediately; later failures are warnings so a paid order is never re-ordered.
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)

	if plan.PayWithBalance.ValueBool() && order.InvoiceID != "" {
		if err := r.client.PayInvoiceWithCredit(ctx, order.InvoiceID); err != nil {
			resp.Diagnostics.AddWarning("Order invoice not paid",
				fmt.Sprintf("Invoice %s could not be paid from the balance: %s. The domain is registered only after the invoice is paid.", order.InvoiceID, err))
		} else {
			plan.InvoicePaid = types.BoolValue(true)
		}
	}

	var configured domainOrderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &configured)...)
	if !configured.RegistrarLock.IsUnknown() && !configured.RegistrarLock.IsNull() {
		if err := r.client.SetDomainReglock(ctx, id, configured.RegistrarLock.ValueBool()); err != nil {
			resp.Diagnostics.AddWarning("Registrar lock not set yet", err.Error())
		}
	}
	if !configured.Autorenew.IsUnknown() && !configured.Autorenew.IsNull() {
		if err := r.client.SetDomainAutorenew(ctx, id, configured.Autorenew.ValueBool()); err != nil {
			resp.Diagnostics.AddWarning("Auto-renew not set yet", err.Error())
		}
	}
	if !configured.IDProtection.IsNull() && !configured.IDProtection.IsUnknown() {
		if err := r.client.SetDomainIDProtection(ctx, id, configured.IDProtection.ValueBool()); err != nil {
			resp.Diagnostics.AddWarning("ID protection not set yet", err.Error())
		}
	}
	r.refresh(ctx, &plan, true)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *domainResource) lookup(ctx context.Context, name string) (map[string]any, error) {
	var raw any
	if err := r.client.Post(ctx, "/api/domain/lookup", client.Query("name", name), &raw); err != nil {
		return nil, err
	}
	m, _ := client.AsMap(raw)
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

func (r *domainResource) nullUnknown(m *domainOrderModel) {
	for _, s := range []*types.String{&m.Status, &m.Expires, &m.OrderNumber, &m.InvoiceID, &m.TLDID} {
		if s.IsUnknown() {
			*s = types.StringNull()
		}
	}
	if m.Nameservers.IsUnknown() {
		m.Nameservers = types.ListNull(types.StringType)
	}
	if m.RegistrarLock.IsUnknown() {
		m.RegistrarLock = types.BoolNull()
	}
	if m.Autorenew.IsUnknown() {
		m.Autorenew = types.BoolNull()
	}
	if m.InvoicePaid.IsUnknown() {
		m.InvoicePaid = types.BoolValue(false)
	}
	if m.Data.IsUnknown() {
		m.Data = types.MapNull(types.StringType)
	}
}

// refresh reads the domain; returns false when it no longer exists.
func (r *domainResource) refresh(ctx context.Context, m *domainOrderModel, afterWrite bool) bool {
	id := m.ID.ValueString()
	dom, err := r.client.GetDomain(ctx, id)
	if err != nil {
		if client.IsNotFound(err) && !afterWrite {
			return false
		}
		r.nullUnknown(m)
		return true
	}
	if dom.Name != "" && m.Name.IsNull() {
		m.Name = types.StringValue(dom.Name)
	}
	m.Status = common.StringOrNull(dom.Status)
	m.Expires = common.StringOrNull(dom.Expires)
	if !afterWrite {
		switch strings.ToLower(dom.Status) {
		case "cancelled", "expired", "transferred away", "fraud", "deleted":
			return false
		}
	}
	if ns, err := r.client.GetDomainNameservers(ctx, id); err == nil && len(ns) > 0 {
		m.Nameservers = common.ListStrings(ns)
	}
	if v, err := r.client.GetDomainReglock(ctx, id); err == nil {
		m.RegistrarLock = types.BoolValue(v)
	}
	if v, err := r.client.GetDomainAutorenew(ctx, id); err == nil {
		m.Autorenew = types.BoolValue(v)
	}
	r.nullUnknown(m)
	return true
}

func (r *domainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state domainOrderModel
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

func (r *domainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state domainOrderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.ID.ValueString()
	plan.ID = state.ID
	plan.OrderNumber, plan.InvoiceID, plan.InvoicePaid = state.OrderNumber, state.InvoiceID, state.InvoicePaid

	if !plan.Nameservers.IsUnknown() && !plan.Nameservers.IsNull() && !plan.Nameservers.Equal(state.Nameservers) {
		ns, d := common.StringsFromList(ctx, plan.Nameservers)
		resp.Diagnostics.Append(d...)
		if err := r.client.SetDomainNameservers(ctx, id, ns); err != nil {
			resp.Diagnostics.AddError("Error updating nameservers", err.Error())
			return
		}
	}
	if !plan.RegistrarLock.IsUnknown() && !plan.RegistrarLock.IsNull() && !plan.RegistrarLock.Equal(state.RegistrarLock) {
		if err := r.client.SetDomainReglock(ctx, id, plan.RegistrarLock.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Error updating registrar lock", err.Error())
			return
		}
	}
	if !plan.Autorenew.IsUnknown() && !plan.Autorenew.IsNull() && !plan.Autorenew.Equal(state.Autorenew) {
		if err := r.client.SetDomainAutorenew(ctx, id, plan.Autorenew.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Error updating auto-renew", err.Error())
			return
		}
	}
	if !plan.IDProtection.IsNull() && !plan.IDProtection.IsUnknown() && !plan.IDProtection.Equal(state.IDProtection) {
		if err := r.client.SetDomainIDProtection(ctx, id, plan.IDProtection.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Error updating ID protection", err.Error())
			return
		}
	}
	r.refresh(ctx, &plan, true)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *domainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state domainOrderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.SetDomainAutorenew(ctx, state.ID.ValueString(), false); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error turning auto-renew off", err.Error())
		return
	}
	resp.Diagnostics.AddWarning("Domain not deleted",
		fmt.Sprintf("Domain %s cannot be deleted through the User API. Auto-renew was turned off and the resource was removed "+
			"from state; the domain stays registered until it expires.", state.Name.ValueString()))
}

func (r *domainResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id := req.ID
	if strings.Contains(id, ".") {
		dom, err := r.client.GetDomainByName(ctx, strings.ToLower(id))
		if err != nil || dom.ID == "" {
			resp.Diagnostics.AddError("Domain not found", fmt.Sprintf("No domain named %q in this account: %v", id, err))
			return
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), dom.Name)...)
		id = dom.ID
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("years"), int64(1))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("pay_with_balance"), false)...)
}
