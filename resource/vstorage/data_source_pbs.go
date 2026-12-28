// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vstorage

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
)

var (
	_ datasource.DataSource              = (*pbsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*pbsDataSource)(nil)
)

// PBSDataSource returns the hitechcloud_pbs data source.
func PBSDataSource() datasource.DataSource {
	return &pbsDataSource{}
}

type pbsDataSource struct {
	client *client.Client
}

type pbsModel struct {
	ID        types.String   `tfsdk:"id"`
	ServiceID types.String   `tfsdk:"service_id"`
	Endpoint  types.String   `tfsdk:"endpoint"`
	Username  types.String   `tfsdk:"username"`
	Namespace types.String   `tfsdk:"namespace"`
	Usage     types.Map      `tfsdk:"usage"`
	Metrics   types.Map      `tfsdk:"metrics"`
	Snapshots []pbsSnapshot  `tfsdk:"snapshots"`
	Groups    []types.String `tfsdk:"groups"`
}

type pbsSnapshot struct {
	ID        types.String `tfsdk:"id"`
	Group     types.String `tfsdk:"group"`
	BackupID  types.String `tfsdk:"backup_id"`
	Size      types.Int64  `tfsdk:"size"`
	CreatedAt types.String `tfsdk:"created_at"`
}

func (d *pbsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pbs"
}

func (d *pbsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "**Deprecated.** The PBS routes (`service/{id}/pbs*`) are not part of the " +
			"HiTechCloud User API, so reading this data source fails with a clear error instead of calling " +
			"a missing endpoint. Manage Proxmox Backup in the client area. It will be removed in v2.",
		DeprecationMessage: pbsNotAvailable,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The service ID (same as `service_id`).",
			},
			"service_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "HiTechCloud service ID (`hb_accounts.id`) of the PBS service.",
			},
			"endpoint":  schema.StringAttribute{Computed: true, MarkdownDescription: "PBS endpoint / hostname."},
			"username":  schema.StringAttribute{Computed: true, MarkdownDescription: "PBS access username."},
			"namespace": schema.StringAttribute{Computed: true, MarkdownDescription: "PBS namespace of the customer."},
			"usage":     schema.MapAttribute{ElementType: types.StringType, Computed: true, MarkdownDescription: "Billing-relevant usage counters (`backup_space`, `snapshots`, `backup_groups`) with units."},
			"metrics":   schema.MapAttribute{ElementType: types.StringType, Computed: true, MarkdownDescription: "Raw metric values keyed by metric name."},
			"snapshots": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Backups in the customer's namespace (newest first).",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":         schema.StringAttribute{Computed: true, MarkdownDescription: "Snapshot identifier."},
						"group":      schema.StringAttribute{Computed: true, MarkdownDescription: "Backup group."},
						"backup_id":  schema.StringAttribute{Computed: true, MarkdownDescription: "Backup ID inside the group."},
						"size":       schema.Int64Attribute{Computed: true, MarkdownDescription: "Snapshot size in bytes; null when PBS does not report a size."},
						"created_at": schema.StringAttribute{Computed: true, MarkdownDescription: "Backup timestamp."},
					},
				},
			},
			"groups": schema.ListAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "Backup groups present in the namespace.",
			},
		},
	}
}

func (d *pbsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

// pbsNotAvailable explains why the PBS data source no longer reads anything.
const pbsNotAvailable = "Proxmox Backup (service/{id}/pbs*) is not available in the HiTechCloud User API; " +
	"manage backups in the client area. This data source will be removed in v2."

func (d *pbsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data pbsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The PBS routes are not part of the User API: fail clearly instead of
	// calling endpoints that always answer 404.
	resp.Diagnostics.AddError("hitechcloud_pbs is not available", pbsNotAvailable)
}
