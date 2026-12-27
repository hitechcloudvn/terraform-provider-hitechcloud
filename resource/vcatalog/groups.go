// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package vcatalog

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	compute "github.com/hitechcloudvn/hitechcloud-compute-sdk/go"
	datacenter "github.com/hitechcloudvn/hitechcloud-datacenter-sdk/go"
	domainsdk "github.com/hitechcloudvn/hitechcloud-domain-sdk/go"
	gpu "github.com/hitechcloudvn/hitechcloud-gpu-sdk/go"
	hostingemail "github.com/hitechcloudvn/hitechcloud-hosting-email-sdk/go"
	managedservices "github.com/hitechcloudvn/hitechcloud-managed-services-sdk/go"
	network "github.com/hitechcloudvn/hitechcloud-network-sdk/go"
	softwarelicenses "github.com/hitechcloudvn/hitechcloud-software-licenses-sdk/go"
	storage "github.com/hitechcloudvn/hitechcloud-storage-sdk/go"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/common"
)

// groupProduct is a product of a User API group, taken from the official
// group SDKs (github.com/hitechcloudvn/hitechcloud-<group>-sdk/go).
type groupProduct struct {
	Key, Title, Page string
	Categories       []string
}

type group struct {
	Key, Title, SDK, Resource string
	Products                  []groupProduct
}

func conv[T any](list []T, f func(T) groupProduct) []groupProduct {
	out := make([]groupProduct, 0, len(list))
	for _, p := range list {
		out = append(out, f(p))
	}
	return out
}

// Groups is the catalogue of User API product groups, built from the
// group SDKs so the provider and the SDKs never drift apart.
func Groups() []group {
	return []group{
		{"compute", "Compute (cloud server, VPS, VDS, private cloud)", "hitechcloud-compute-sdk", "hitechcloud_cloud_server",
			conv(compute.Products, func(p compute.Product) groupProduct { return groupProduct{p.Key, p.Title, p.Page, p.Categories} })},
		{"datacenter", "Data center (dedicated, colocation)", "hitechcloud-datacenter-sdk", "hitechcloud_dedicated_server",
			conv(datacenter.Products, func(p datacenter.Product) groupProduct { return groupProduct{p.Key, p.Title, p.Page, p.Categories} })},
		{"gpu", "Cloud GPU", "hitechcloud-gpu-sdk", "hitechcloud_gpu_server",
			conv(gpu.Products, func(p gpu.Product) groupProduct { return groupProduct{p.Key, p.Title, p.Page, p.Categories} })},
		{"storage", "Storage & backup (S3, vStorage, NAS)", "hitechcloud-storage-sdk", "hitechcloud_storage_service",
			conv(storage.Products, func(p storage.Product) groupProduct { return groupProduct{p.Key, p.Title, p.Page, p.Categories} })},
		{"network", "Network services", "hitechcloud-network-sdk", "hitechcloud_service",
			conv(network.Products, func(p network.Product) groupProduct { return groupProduct{p.Key, p.Title, p.Page, p.Categories} })},
		{"hosting-email", "Hosting & e-mail", "hitechcloud-hosting-email-sdk", "hitechcloud_hosting",
			conv(hostingemail.Products, func(p hostingemail.Product) groupProduct {
				return groupProduct{p.Key, p.Title, p.Page, p.Categories}
			})},
		{"domain", "Domains & DNS hosting", "hitechcloud-domain-sdk", "hitechcloud_domain",
			conv(domainsdk.Products, func(p domainsdk.Product) groupProduct { return groupProduct{p.Key, p.Title, p.Page, p.Categories} })},
		{"software-licenses", "Software licences", "hitechcloud-software-licenses-sdk", "hitechcloud_license",
			conv(softwarelicenses.Products, func(p softwarelicenses.Product) groupProduct {
				return groupProduct{p.Key, p.Title, p.Page, p.Categories}
			})},
		{"managed-services", "Managed services", "hitechcloud-managed-services-sdk", "hitechcloud_service",
			conv(managedservices.Products, func(p managedservices.Product) groupProduct {
				return groupProduct{p.Key, p.Title, p.Page, p.Categories}
			})},
	}
}

func findGroup(key string) (group, error) {
	keys := []string{}
	for _, g := range Groups() {
		if g.Key == key {
			return g, nil
		}
		keys = append(keys, g.Key)
	}
	return group{}, fmt.Errorf("unknown group %q; known: %s", key, strings.Join(keys, ", "))
}

type productGroupsModel struct {
	ID     types.String `tfsdk:"id"`
	Group  types.String `tfsdk:"group"`
	Groups []groupItem  `tfsdk:"groups"`
}

type groupItem struct {
	Key      types.String  `tfsdk:"key"`
	Title    types.String  `tfsdk:"title"`
	SDK      types.String  `tfsdk:"sdk"`
	Resource types.String  `tfsdk:"resource"`
	Products []productItem `tfsdk:"products"`
}

type productItem struct {
	Key        types.String `tfsdk:"key"`
	Title      types.String `tfsdk:"title"`
	Page       types.String `tfsdk:"page"`
	Categories types.List   `tfsdk:"categories"`
}

// ProductGroupsDataSource returns the hitechcloud_product_groups data source.
func ProductGroupsDataSource() datasource.DataSource {
	return &common.SimpleDataSource[productGroupsModel]{
		TypeSuffix: "_product_groups",
		Spec: schema.Schema{
			MarkdownDescription: "Lists the HiTechCloud User API product groups, their products and the portal category " +
				"slugs (`category_url` of a service) that belong to each product, as published by the official group SDKs. " +
				"Offline: no API call. `resource` names the Terraform resource that orders products of the group.",
			Attributes: map[string]schema.Attribute{
				"id":    str("Constant `product_groups` or the group key."),
				"group": schema.StringAttribute{Optional: true, MarkdownDescription: "Only this group (`compute`, `datacenter`, `gpu`, `storage`, `network`, `hosting-email`, `domain`, `software-licenses`, `managed-services`)."},
				"groups": schema.ListNestedAttribute{
					Computed: true,
					NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
						"key": str("Group key."), "title": str("Group title."), "sdk": str("Official SDK repository."),
						"resource": str("Terraform resource used to order products of this group."),
						"products": schema.ListNestedAttribute{
							Computed: true,
							NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
								"key": str("Product key."), "title": str("Product title."), "page": str("Product page on hitechcloud.vn."),
								"categories": schema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "Portal category slugs."},
							}},
							MarkdownDescription: "Products.",
						},
					}},
					MarkdownDescription: "Groups.",
				},
			},
		},
		ReadFunc: func(_ context.Context, _ *client.Client, m *productGroupsModel, diags *diag.Diagnostics) {
			groups := Groups()
			m.ID = types.StringValue("product_groups")
			if k := m.Group.ValueString(); k != "" {
				g, err := findGroup(k)
				if err != nil {
					diags.AddError("Unknown group", err.Error())
					return
				}
				groups = []group{g}
				m.ID = types.StringValue(k)
			}
			m.Groups = []groupItem{}
			for _, g := range groups {
				gi := groupItem{Key: types.StringValue(g.Key), Title: types.StringValue(g.Title), SDK: types.StringValue(g.SDK),
					Resource: types.StringValue(g.Resource), Products: []productItem{}}
				for _, p := range g.Products {
					gi.Products = append(gi.Products, productItem{Key: types.StringValue(p.Key), Title: types.StringValue(p.Title),
						Page: types.StringValue(p.Page), Categories: common.ListStrings(p.Categories)})
				}
				m.Groups = append(m.Groups, gi)
			}
		},
	}
}

type groupServicesModel struct {
	Group    types.String       `tfsdk:"group"`
	Product  types.String       `tfsdk:"product"`
	ID       types.String       `tfsdk:"id"`
	Services []groupServiceItem `tfsdk:"services"`
}

type groupServiceItem struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Domain   types.String `tfsdk:"domain"`
	Status   types.String `tfsdk:"status"`
	Category types.String `tfsdk:"category"`
	Product  types.String `tfsdk:"product"`
	NextDue  types.String `tfsdk:"next_due"`
}

// GroupServicesDataSource returns the hitechcloud_group_services data source.
func GroupServicesDataSource() datasource.DataSource {
	return &common.SimpleDataSource[groupServicesModel]{
		TypeSuffix: "_group_services",
		Spec: schema.Schema{
			MarkdownDescription: "Lists the services of the account that belong to a product group (and optionally one product " +
				"of it), matched on the service `category_url` with the group SDK catalogue. Use it as the per-group " +
				"data source: `group = \"compute\"` for cloud servers, `\"datacenter\"` for dedicated servers, `\"gpu\"`, " +
				"`\"storage\"`, `\"hosting-email\"`, `\"software-licenses\"`, ...",
			Attributes: map[string]schema.Attribute{
				"group":   reqStr("Group key (see `hitechcloud_product_groups`)."),
				"product": schema.StringAttribute{Optional: true, MarkdownDescription: "Only this product key of the group."},
				"id":      str("`group` or `group/product`."),
				"services": schema.ListNestedAttribute{
					Computed: true,
					NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
						"id": str("Service ID."), "name": str("Product name."), "domain": str("Domain / hostname."),
						"status": str("Status."), "category": str("Category slug (`category_url`)."),
						"product": str("Matched product key."), "next_due": str("Next due date."),
					}},
					MarkdownDescription: "Matching services.",
				},
			},
		},
		ReadFunc: func(ctx context.Context, c *client.Client, m *groupServicesModel, diags *diag.Diagnostics) {
			g, err := findGroup(m.Group.ValueString())
			if err != nil {
				diags.AddError("Unknown group", err.Error())
				return
			}
			slugs := map[string]string{}
			for _, p := range g.Products {
				if m.Product.ValueString() != "" && p.Key != m.Product.ValueString() {
					continue
				}
				for _, cat := range p.Categories {
					if _, seen := slugs[cat]; !seen {
						slugs[cat] = p.Key
					}
				}
			}
			if len(slugs) == 0 {
				diags.AddError("Unknown product", fmt.Sprintf("Group %s has no product %q.", g.Key, m.Product.ValueString()))
				return
			}
			var raw any
			if err := c.Get(ctx, "/api/service", nil, &raw); err != nil {
				diags.AddError("Error listing services", err.Error())
				return
			}
			m.ID = m.Group
			if m.Product.ValueString() != "" {
				m.ID = types.StringValue(client.FormatID(m.Group.ValueString(), m.Product.ValueString()))
			}
			m.Services = []groupServiceItem{}
			for _, it := range client.ExtractList(raw, "services") {
				cat := client.FirstString(it, "category_url", "category_slug")
				key, ok := slugs[cat]
				if !ok {
					continue
				}
				m.Services = append(m.Services, groupServiceItem{
					ID: types.StringValue(client.FirstString(it, "id")), Name: types.StringValue(client.FirstString(it, "name")),
					Domain: types.StringValue(client.FirstString(it, "domain")), Status: types.StringValue(client.FirstString(it, "status")),
					Category: types.StringValue(cat), Product: types.StringValue(key), NextDue: types.StringValue(client.FirstString(it, "next_due")),
				})
			}
			sort.Slice(m.Services, func(i, j int) bool { return m.Services[i].ID.ValueString() < m.Services[j].ID.ValueString() })
		},
	}
}
