// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vstorage

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/common"
)

var (
	_ resource.Resource                = (*s3AccessKeyResource)(nil)
	_ resource.ResourceWithConfigure   = (*s3AccessKeyResource)(nil)
	_ resource.ResourceWithImportState = (*s3AccessKeyResource)(nil)
)

// S3AccessKeyResource returns the hitechcloud_s3_access_key resource.
func S3AccessKeyResource() resource.Resource { return &s3AccessKeyResource{} }

type s3AccessKeyResource struct{ client *client.Client }

type s3AccessKeyModel struct {
	ID              types.String `tfsdk:"id"`
	ServiceID       types.String `tfsdk:"service_id"`
	RotateOnCreate  types.Bool   `tfsdk:"rotate_on_create"`
	RotationTrigger types.String `tfsdk:"rotation_trigger"`
	AccessKey       types.String `tfsdk:"access_key"`
	SecretKey       types.String `tfsdk:"secret_key"`
	Endpoint        types.String `tfsdk:"endpoint"`
	Region          types.String `tfsdk:"region"`
}

func (r *s3AccessKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_s3_access_key"
}

func (r *s3AccessKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Exposes and rotates the main S3 access key pair of a HiTechCloud S3 storage service. " +
			"Reads `GET /service/{id}/s3/credentials`; rotation calls `POST /service/{id}/s3/key`, which replaces the " +
			"**secret** in place (the access key ID stays the same).\n\n" +
			"~> **Rotation breaks clients:** every application using the old secret stops working immediately. " +
			"Rotation happens only when `rotate_on_create = true` at creation or when `rotation_trigger` changes.\n\n" +
			"~> **Destroy:** the main key of a storage service cannot be deleted through the API; destroy only removes " +
			"the resource from state and the key keeps working. Use `hitechcloud_s3_subuser` for revocable keys.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Same as `service_id`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"service_id": schema.StringAttribute{
				Required: true, MarkdownDescription: "S3 storage service ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"rotate_on_create": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Rotate the secret when the resource is created. Defaults to `false` (adopt the current key).",
			},
			"rotation_trigger": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Any value; changing it rotates the secret (e.g. a date or `time_rotating` output).",
			},
			"access_key": schema.StringAttribute{Computed: true, MarkdownDescription: "Access key ID."},
			"secret_key": schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Secret access key (stored in state: protect your state)."},
			"endpoint":   schema.StringAttribute{Computed: true, MarkdownDescription: "S3 endpoint."},
			"region":     schema.StringAttribute{Computed: true, MarkdownDescription: "S3 region."},
		},
	}
}

func (r *s3AccessKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *s3AccessKeyResource) rotate(ctx context.Context, serviceID string) error {
	return r.client.Post(ctx, "/api/service/"+client.PathEscape(serviceID)+"/s3/key", nil, nil)
}

func (r *s3AccessKeyResource) read(ctx context.Context, m *s3AccessKeyModel) error {
	creds, err := r.client.GetS3Credentials(ctx, m.ServiceID.ValueString())
	if err != nil {
		return err
	}
	m.ID = m.ServiceID
	m.AccessKey = common.StringOrNull(client.FirstString(creds, "access_key", "credentials.access_key", "keys.0.access_key", "access_key_id", "accesskey"))
	m.SecretKey = common.StringOrNull(client.FirstString(creds, "secret_key", "credentials.secret_key", "keys.0.secret_key", "secret_access_key", "secretkey"))
	m.Endpoint = common.StringOrNull(client.FirstString(creds, "endpoint", "url", "host"))
	m.Region = common.StringOrNull(client.FirstString(creds, "region"))
	return nil
}

func (r *s3AccessKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan s3AccessKeyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.RotateOnCreate.ValueBool() {
		if err := r.rotate(ctx, plan.ServiceID.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error rotating S3 secret key", err.Error())
			return
		}
	}
	if err := r.read(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error reading S3 credentials", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *s3AccessKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state s3AccessKeyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.read(ctx, &state); err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading S3 credentials", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *s3AccessKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state s3AccessKeyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !plan.RotationTrigger.Equal(state.RotationTrigger) {
		if err := r.rotate(ctx, plan.ServiceID.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error rotating S3 secret key", err.Error())
			return
		}
	}
	if err := r.read(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error reading S3 credentials", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *s3AccessKeyResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning("S3 key not deleted",
		"The main S3 key of a storage service cannot be deleted through the User API; it was removed from Terraform state only and keeps working.")
}

func (r *s3AccessKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("rotate_on_create"), false)...)
}
