// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package provider_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/provider"
)

func TestProviderMetadata(t *testing.T) {
	p := provider.New("test")()
	var resp fwprovider.MetadataResponse
	p.Metadata(context.Background(), fwprovider.MetadataRequest{}, &resp)

	if resp.TypeName != "hitechcloud" {
		t.Fatalf("TypeName = %q, want hitechcloud", resp.TypeName)
	}
	if resp.Version != "test" {
		t.Fatalf("Version = %q, want test", resp.Version)
	}
}

func TestProviderSchemaHasConfigAttributes(t *testing.T) {
	p := provider.New("test")()
	var resp fwprovider.SchemaResponse
	p.Schema(context.Background(), fwprovider.SchemaRequest{}, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", resp.Diagnostics)
	}
	for _, attr := range []string{"token", "refresh_token", "username", "password", "base_url", "ote", "endpoint", "request_timeout", "max_retries"} {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Fatalf("schema is missing attribute %q", attr)
		}
	}
}

func TestProviderRegistersResourcesAndDataSources(t *testing.T) {
	ctx := context.Background()
	p := provider.New("test")()

	resources := p.Resources(ctx)
	if len(resources) != 47 {
		t.Fatalf("Resources() count = %d, want 47", len(resources))
	}
	dataSources := p.DataSources(ctx)
	if len(dataSources) != 61 {
		t.Fatalf("DataSources() count = %d, want 61", len(dataSources))
	}

	seen := map[string]bool{}
	for _, f := range resources {
		r := f()
		var md resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "hitechcloud"}, &md)
		if seen[md.TypeName] {
			t.Fatalf("duplicate resource type %s", md.TypeName)
		}
		seen[md.TypeName] = true
		var sr resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &sr)
		if sr.Diagnostics.HasError() {
			t.Fatalf("%s schema: %v", md.TypeName, sr.Diagnostics)
		}
		if d := sr.Schema.ValidateImplementation(ctx); d.HasError() {
			t.Fatalf("%s schema invalid: %v", md.TypeName, d)
		}
		if _, ok := r.(resource.ResourceWithImportState); !ok {
			t.Errorf("%s does not support import", md.TypeName)
		}
		if sr.Schema.MarkdownDescription == "" {
			t.Errorf("%s has no description", md.TypeName)
		}
		assertExample(t, filepath.Join("..", "examples", "resources", md.TypeName, "resource.tf"))
		assertExample(t, filepath.Join("..", "examples", "resources", md.TypeName, "import.sh"))
	}
	for _, want := range []string{
		"hitechcloud_service", "hitechcloud_cloud_server", "hitechcloud_dedicated_server", "hitechcloud_gpu_server",
		"hitechcloud_storage_service", "hitechcloud_hosting", "hitechcloud_license", "hitechcloud_domain",
		"hitechcloud_ssl_certificate", "hitechcloud_s3_access_key", "hitechcloud_pve_snapshot", "hitechcloud_cloudns_record",
		"hitechcloud_s3_bucket", "hitechcloud_s3_subuser", "hitechcloud_dns_zone", "hitechcloud_dns_record",
		"hitechcloud_domain_dns_record", "hitechcloud_vm", "hitechcloud_pve_backup", "hitechcloud_service_ip",
	} {
		if !seen[want] {
			t.Errorf("resource %s is not registered", want)
		}
	}

	dsSeen := map[string]bool{}
	for _, f := range dataSources {
		d := f()
		var md datasource.MetadataResponse
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "hitechcloud"}, &md)
		if dsSeen[md.TypeName] {
			t.Fatalf("duplicate data source type %s", md.TypeName)
		}
		dsSeen[md.TypeName] = true
		var sr datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &sr)
		if sr.Diagnostics.HasError() {
			t.Fatalf("%s schema: %v", md.TypeName, sr.Diagnostics)
		}
		if d := sr.Schema.ValidateImplementation(ctx); d.HasError() {
			t.Fatalf("%s schema invalid: %v", md.TypeName, d)
		}
		assertExample(t, filepath.Join("..", "examples", "data-sources", md.TypeName, "data-source.tf"))
	}
	for _, want := range []string{
		"hitechcloud_account", "hitechcloud_balance", "hitechcloud_categories", "hitechcloud_subcategories",
		"hitechcloud_products", "hitechcloud_product", "hitechcloud_invoices", "hitechcloud_invoice", "hitechcloud_order_quote",
		"hitechcloud_product_groups", "hitechcloud_group_services", "hitechcloud_server_power", "hitechcloud_license",
		"hitechcloud_certificate", "hitechcloud_ssl_products", "hitechcloud_s3_credentials", "hitechcloud_cloudns_zones",
		"hitechcloud_cloudns_records", "hitechcloud_domain", "hitechcloud_dns_zones",
	} {
		if !dsSeen[want] {
			t.Errorf("data source %s is not registered", want)
		}
	}
}

func TestProviderServerSchemaIsValid(t *testing.T) {
	srv := providerserver.NewProtocol6(provider.New("test")())()
	resp, err := srv.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("provider schema error: %s: %s", d.Summary, d.Detail)
		}
	}
}

func assertExample(t *testing.T, file string) {
	t.Helper()
	if _, err := os.Stat(file); err != nil {
		t.Errorf("missing example %s", file)
	}
}
