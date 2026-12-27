// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vserver

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/common"
)

var (
	_ resource.Resource                = (*pveSnapshotResource)(nil)
	_ resource.ResourceWithConfigure   = (*pveSnapshotResource)(nil)
	_ resource.ResourceWithImportState = (*pveSnapshotResource)(nil)
)

// PVESnapshotResource returns the hitechcloud_pve_snapshot resource.
func PVESnapshotResource() resource.Resource { return &pveSnapshotResource{} }

type pveSnapshotResource struct{ client *client.Client }

type pveSnapshotModel struct {
	ID          types.String `tfsdk:"id"`
	ServiceID   types.String `tfsdk:"service_id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	SnapTime    types.String `tfsdk:"snaptime"`
}

func (r *pveSnapshotResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pve_snapshot"
}

func (r *pveSnapshotResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Takes a snapshot of a HiTechCloud cloud server / VPS (Proxmox module, " +
			"`POST /service/{id}/htcpve/snapshots`), subject to the product's snapshot limit.\n\n" +
			"~> **Destroy:** the User API has no endpoint to delete or roll back a snapshot; destroy removes it " +
			"from Terraform state only (delete it in the portal to free the slot).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, MarkdownDescription: "`service_id/name`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"service_id": schema.StringAttribute{Required: true, MarkdownDescription: "Cloud server service ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"name": schema.StringAttribute{Required: true, MarkdownDescription: "Snapshot name (invalid characters are replaced by the API).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"description": schema.StringAttribute{Optional: true, MarkdownDescription: "Free-text description.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"snaptime": schema.StringAttribute{Computed: true, MarkdownDescription: "Snapshot time reported by the API.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		},
	}
}

func (r *pveSnapshotResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// find returns the snapshot entry with this name (nil when absent).
func (r *pveSnapshotResource) find(ctx context.Context, serviceID, name string) (map[string]any, error) {
	list, err := r.client.ListPVESnapshots(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	for _, it := range list {
		if m, ok := client.AsMap(it); ok && client.FirstString(m, "name", "snapname", "id") == name {
			return m, nil
		}
	}
	return nil, nil
}

func (r *pveSnapshotResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pveSnapshotModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	res, err := r.client.CreatePVESnapshot(ctx, plan.ServiceID.ValueString(), plan.Name.ValueString(), plan.Description.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating snapshot", err.Error())
		return
	}
	// The API may sanitise the name; prefer the name it reports.
	if n := client.FirstString(res, "name", "snapname", "snapshot.name"); n != "" && n != plan.Name.ValueString() {
		resp.Diagnostics.AddWarning("Snapshot name changed by the API", fmt.Sprintf("Requested %q, stored as %q.", plan.Name.ValueString(), n))
	}
	plan.ID = types.StringValue(client.FormatID(plan.ServiceID.ValueString(), plan.Name.ValueString()))
	plan.SnapTime = types.StringNull()
	if m, err := r.find(ctx, plan.ServiceID.ValueString(), plan.Name.ValueString()); err == nil && m != nil {
		plan.SnapTime = common.StringOrNull(client.FirstString(m, "snaptime", "time", "created"))
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pveSnapshotResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pveSnapshotModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	m, err := r.find(ctx, state.ServiceID.ValueString(), state.Name.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading snapshots", err.Error())
		return
	}
	if m == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	if d := client.FirstString(m, "description"); d != "" {
		state.Description = types.StringValue(d)
	}
	state.SnapTime = common.StringOrNull(client.FirstString(m, "snaptime", "time", "created"))
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pveSnapshotResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan pveSnapshotModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pveSnapshotResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning("Snapshot not deleted",
		"The HiTechCloud User API has no snapshot deletion endpoint; the snapshot was removed from Terraform state only.")
}

func (r *pveSnapshotResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := client.SplitID(req.ID, 2)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Expected service_id/snapshot_name: "+err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), parts[1])...)
}
