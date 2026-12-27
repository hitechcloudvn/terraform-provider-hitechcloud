// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
)

// SimpleDataSource is a read-only data source built from a schema and a read
// function over a model type T. It removes the Configure/Metadata
// boilerplate shared by the small lookup data sources.
type SimpleDataSource[T any] struct {
	TypeSuffix string
	Spec       schema.Schema
	ReadFunc   func(ctx context.Context, c *client.Client, m *T, diags *diag.Diagnostics)

	client *client.Client
}

var _ datasource.DataSourceWithConfigure = (*SimpleDataSource[struct{}])(nil)

// Metadata implements datasource.DataSource.
func (d *SimpleDataSource[T]) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + d.TypeSuffix
}

// Schema implements datasource.DataSource.
func (d *SimpleDataSource[T]) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = d.Spec
}

// Configure implements datasource.DataSourceWithConfigure.
func (d *SimpleDataSource[T]) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	cli, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	d.client = cli
}

// Read implements datasource.DataSource.
func (d *SimpleDataSource[T]) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m T
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	d.ReadFunc(ctx, d.client, &m, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
