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

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
)

var (
	_ resource.Resource                = (*vmRDNSResource)(nil)
	_ resource.ResourceWithConfigure   = (*vmRDNSResource)(nil)
	_ resource.ResourceWithImportState = (*vmRDNSResource)(nil)
)

// VMRDNSResource returns the hitechcloud_vm_rdns resource.
func VMRDNSResource() resource.Resource {
	return &vmRDNSResource{}
}

type vmRDNSResource struct {
	client *client.Client
}

// vmRDNSNotAvailable explains why hitechcloud_vm_rdns no longer manages anything.
const vmRDNSNotAvailable = "VM-level reverse DNS (service/{id}/vms/{vmid}/rdns) is not available in the " +
	"HiTechCloud User API; use the hitechcloud_rdns resource (service/{id}/rdns). This resource will be removed in v2."

func (r *vmRDNSResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm_rdns"
}

func (r *vmRDNSResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "**Deprecated.** The User API has no VM-level rDNS route " +
			"(`service/{id}/vms/{vmid}/rdns`); use `hitechcloud_rdns` (`service/{id}/rdns`). " +
			"Create/update fail with a clear error; existing state is kept on refresh and dropped on destroy.",
		DeprecationMessage: vmRDNSNotAvailable,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Composite identifier `service_id/vm_id/ip`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"service_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "ID of the hosted service owning the VM. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"vm_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "VM identifier. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ip": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "IP address to configure. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"hostname": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Reverse DNS hostname (PTR) of the IP address; empty clears it.",
			},
		},
	}
}

func (r *vmRDNSResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	cli, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData),
		)
		return
	}
	r.client = cli
}

func (r *vmRDNSResource) Create(_ context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError("hitechcloud_vm_rdns is not available", vmRDNSNotAvailable)
}

// Read keeps the existing state (with a warning) so configurations created
// before v1.4.0 can still be planned and removed.
func (r *vmRDNSResource) Read(_ context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	resp.Diagnostics.AddWarning("hitechcloud_vm_rdns is not available", vmRDNSNotAvailable)
}

func (r *vmRDNSResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("hitechcloud_vm_rdns is not available", vmRDNSNotAvailable)
}

// Delete only removes the resource from the state: there is no API to call.
func (r *vmRDNSResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning("hitechcloud_vm_rdns removed from state only", vmRDNSNotAvailable)
}

func (r *vmRDNSResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id := req.ID
	parts, err := client.SplitID(id, 3)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf(
			"Expected import ID in the format service_id/vm_id/ip: %s", err))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vm_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("ip"), parts[2])...)
}
