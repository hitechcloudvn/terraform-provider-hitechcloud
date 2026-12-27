// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vdns

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/common"
)

var (
	_ resource.Resource                = (*cloudnsRecordResource)(nil)
	_ resource.ResourceWithConfigure   = (*cloudnsRecordResource)(nil)
	_ resource.ResourceWithImportState = (*cloudnsRecordResource)(nil)
)

// CloudnsRecordResource returns the hitechcloud_cloudns_record resource.
func CloudnsRecordResource() resource.Resource { return &cloudnsRecordResource{} }

type cloudnsRecordResource struct{ client *client.Client }

type cloudnsRecordModel struct {
	ID        types.String `tfsdk:"id"`
	ServiceID types.String `tfsdk:"service_id"`
	Zone      types.String `tfsdk:"zone"`
	RecordID  types.String `tfsdk:"record_id"`
	Type      types.String `tfsdk:"type"`
	Name      types.String `tfsdk:"name"`
	Content   types.String `tfsdk:"content"`
	TTL       types.String `tfsdk:"ttl"`
	Priority  types.String `tfsdk:"priority"`
}

func (r *cloudnsRecordResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cloudns_record"
}

func (r *cloudnsRecordResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a record in a managed DNS (ClouDNS) zone that belongs to a HiTechCloud DNS " +
			"service (`/service/{id}/cloudns/zone/{domain}/record`). Zones of DNS hosting services using the " +
			"HiTechCloud DNS module are managed with `hitechcloud_dns_zone` / `hitechcloud_dns_record`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, MarkdownDescription: "`service_id/zone/record_id`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"service_id": schema.StringAttribute{Required: true, MarkdownDescription: "DNS service ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"zone": schema.StringAttribute{Required: true, MarkdownDescription: "Zone (domain) name.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"record_id": schema.StringAttribute{Computed: true, MarkdownDescription: "Record ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"type":     schema.StringAttribute{Required: true, MarkdownDescription: "Record type (A, AAAA, CNAME, MX, TXT, ...)."},
			"name":     schema.StringAttribute{Required: true, MarkdownDescription: "Host name (`@` or empty for the apex)."},
			"content":  schema.StringAttribute{Required: true, MarkdownDescription: "Record value."},
			"ttl":      schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("3600"), MarkdownDescription: "TTL in seconds. Defaults to `3600`."},
			"priority": schema.StringAttribute{Optional: true, MarkdownDescription: "Priority (MX/SRV)."},
		},
	}
}

func (r *cloudnsRecordResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func toRecord(m cloudnsRecordModel) client.CloudnsRecord {
	return client.CloudnsRecord{
		ID: m.RecordID.ValueString(), Type: strings.ToUpper(m.Type.ValueString()), Name: m.Name.ValueString(),
		Content: m.Content.ValueString(), TTL: m.TTL.ValueString(), Priority: m.Priority.ValueString(),
	}
}

func (r *cloudnsRecordResource) find(ctx context.Context, m cloudnsRecordModel, byContent bool) (*client.CloudnsRecord, error) {
	recs, err := r.client.ListCloudnsRecords(ctx, m.ServiceID.ValueString(), m.Zone.ValueString())
	if err != nil {
		return nil, err
	}
	for i := range recs {
		rec := recs[i]
		if !byContent && rec.ID == m.RecordID.ValueString() {
			return &rec, nil
		}
		if byContent && strings.EqualFold(rec.Type, m.Type.ValueString()) && rec.Name == m.Name.ValueString() && rec.Content == m.Content.ValueString() {
			return &rec, nil
		}
	}
	return nil, nil
}

func (r *cloudnsRecordResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan cloudnsRecordModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := r.client.CreateCloudnsRecord(ctx, plan.ServiceID.ValueString(), plan.Zone.ValueString(), toRecord(plan))
	if err != nil {
		resp.Diagnostics.AddError("Error creating DNS record", err.Error())
		return
	}
	if id == "" {
		rec, err := r.find(ctx, plan, true)
		if err != nil || rec == nil {
			resp.Diagnostics.AddError("DNS record created but not found", fmt.Sprintf("The API returned no record ID and the record could not be found: %v", err))
			return
		}
		id = rec.ID
	}
	plan.RecordID = types.StringValue(id)
	plan.ID = types.StringValue(client.FormatID(plan.ServiceID.ValueString(), plan.Zone.ValueString(), id))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cloudnsRecordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state cloudnsRecordModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rec, err := r.find(ctx, state, false)
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading DNS records", err.Error())
		return
	}
	if rec == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	state.Type = types.StringValue(rec.Type)
	state.Name = types.StringValue(rec.Name)
	state.Content = types.StringValue(rec.Content)
	if rec.TTL != "" {
		state.TTL = types.StringValue(rec.TTL)
	}
	if rec.Priority != "" && rec.Priority != "0" || !state.Priority.IsNull() {
		state.Priority = common.StringOrNull(rec.Priority)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *cloudnsRecordResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state cloudnsRecordModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.ID, plan.RecordID = state.ID, state.RecordID
	if err := r.client.UpdateCloudnsRecord(ctx, plan.ServiceID.ValueString(), plan.Zone.ValueString(), toRecord(plan)); err != nil {
		resp.Diagnostics.AddError("Error updating DNS record", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *cloudnsRecordResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state cloudnsRecordModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteCloudnsRecord(ctx, state.ServiceID.ValueString(), state.Zone.ValueString(), state.RecordID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting DNS record", err.Error())
	}
}

func (r *cloudnsRecordResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := client.SplitID(req.ID, 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Expected service_id/zone/record_id: "+err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zone"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("record_id"), parts[2])...)
}
