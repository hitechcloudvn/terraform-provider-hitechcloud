// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vaccount

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
)

var (
	_ datasource.DataSource              = (*mfaStatusDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*mfaStatusDataSource)(nil)
)

// MFAStatusDataSource returns the hitechcloud_mfa_status data source.
func MFAStatusDataSource() datasource.DataSource {
	return &mfaStatusDataSource{}
}

type mfaStatusDataSource struct {
	client *client.Client
}

type mfaStatusModel struct {
	ID                 types.String `tfsdk:"id"`
	UserType           types.String `tfsdk:"user_type"`
	UserID             types.String `tfsdk:"user_id"`
	PasskeyStatus      types.Map    `tfsdk:"passkey_status"`
	EmailMFAStatus     types.Map    `tfsdk:"email_mfa_status"`
	PasskeyCredentials []passkeyRow `tfsdk:"passkey_credentials"`
	EmailMFACodes      []mfaCodeRow `tfsdk:"email_mfa_codes"`
}

type passkeyRow struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	CreatedAt  types.String `tfsdk:"created_at"`
	LastUsedAt types.String `tfsdk:"last_used_at"`
}

type mfaCodeRow struct {
	ID        types.String `tfsdk:"id"`
	Purpose   types.String `tfsdk:"purpose"`
	Status    types.String `tfsdk:"status"`
	CreatedAt types.String `tfsdk:"created_at"`
}

func (d *mfaStatusDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mfa_status"
}

func (d *mfaStatusDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "**Deprecated.** The Passkey v2 / Email MFA v2 routes (`passkeyv2/*`, " +
			"`email_mfa_v2/*`) are not part of the HiTechCloud User API, so reading this data source fails " +
			"with a clear error instead of calling a missing endpoint. It will be removed in v2.",
		DeprecationMessage: mfaStatusNotAvailable,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Composite identifier `user_type/user_id`.",
			},
			"user_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "User type, for example `client`.",
			},
			"user_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "User identifier.",
			},
			"passkey_status":   schema.MapAttribute{ElementType: types.StringType, Computed: true, MarkdownDescription: "Passkey MFA status fields."},
			"email_mfa_status": schema.MapAttribute{ElementType: types.StringType, Computed: true, MarkdownDescription: "Email MFA status fields."},
			"passkey_credentials": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Registered passkey credentials.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":           schema.StringAttribute{Computed: true, MarkdownDescription: "Credential identifier."},
						"name":         schema.StringAttribute{Computed: true, MarkdownDescription: "Credential label."},
						"created_at":   schema.StringAttribute{Computed: true, MarkdownDescription: "Registration timestamp."},
						"last_used_at": schema.StringAttribute{Computed: true, MarkdownDescription: "Last usage timestamp."},
					},
				},
			},
			"email_mfa_codes": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Email MFA codes / purposes on file.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":         schema.StringAttribute{Computed: true, MarkdownDescription: "Code entry identifier."},
						"purpose":    schema.StringAttribute{Computed: true, MarkdownDescription: "Purpose of the code."},
						"status":     schema.StringAttribute{Computed: true, MarkdownDescription: "Code status."},
						"created_at": schema.StringAttribute{Computed: true, MarkdownDescription: "Creation timestamp."},
					},
				},
			},
		},
	}
}

func (d *mfaStatusDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	cli, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData),
		)
		return
	}
	d.client = cli
}

// mfaStatusNotAvailable explains why hitechcloud_mfa_status no longer reads anything.
const mfaStatusNotAvailable = "Passkey v2 / Email MFA v2 (passkeyv2/*, email_mfa_v2/*) are not available in the " +
	"HiTechCloud User API; manage MFA in the client area. This data source will be removed in v2."

func (d *mfaStatusDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data mfaStatusModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.AddError("hitechcloud_mfa_status is not available", mfaStatusNotAvailable)
}
