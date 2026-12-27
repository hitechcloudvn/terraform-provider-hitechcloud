// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

// Package provider implements the Terraform provider for the HiTechCloud User
// API. The HTTP layer is the official HiTechCloud Go SDK (wrapped by /client),
// the provider entry point lives in /provider and the Terraform resources and
// data sources in /resource/<group>.
package provider

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hitechcloudvn/terraform-provider-hitechcloud/client"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vaccount"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vaifactory"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vbilling"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vcatalog"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vdns"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vdomain"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vorder"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vportal"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vserver"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vssl"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vstorage"
	"github.com/hitechcloudvn/terraform-provider-hitechcloud/resource/vsupport"
)

// Environment variable names honoured by the provider.
const (
	EnvToken      = "HITECHCLOUD_TOKEN"
	EnvBaseURL    = "HITECHCLOUD_API_URL"
	EnvOTE        = "HITECHCLOUD_OTE"
	EnvEndpoint   = "HITECHCLOUD_ENDPOINT" // deprecated alias of HITECHCLOUD_API_URL
	EnvTimeout    = "HITECHCLOUD_REQUEST_TIMEOUT"
	EnvMaxRetries = "HITECHCLOUD_MAX_RETRIES"
	EnvUsername   = "HITECHCLOUD_USERNAME"
	EnvPassword   = "HITECHCLOUD_PASSWORD"
	EnvRefresh    = "HITECHCLOUD_REFRESH_TOKEN"
)

// Ensure the provider fully satisfies the framework interfaces.
var _ provider.Provider = (*hiTechCloudProvider)(nil)

// hiTechCloudProvider implements provider.Provider.
type hiTechCloudProvider struct {
	version string
}

// New returns the provider factory used by main.go.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &hiTechCloudProvider{version: version}
	}
}

// providerModel maps provider schema data.
type providerModel struct {
	Token        types.String `tfsdk:"token"`
	RefreshToken types.String `tfsdk:"refresh_token"`
	Username     types.String `tfsdk:"username"`
	Password     types.String `tfsdk:"password"`
	BaseURL      types.String `tfsdk:"base_url"`
	OTE          types.Bool   `tfsdk:"ote"`
	Endpoint     types.String `tfsdk:"endpoint"`
	Timeout      types.String `tfsdk:"request_timeout"`
	MaxRetries   types.Int64  `tfsdk:"max_retries"`
}

func (p *hiTechCloudProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "hitechcloud"
	resp.Version = p.version
}

func (p *hiTechCloudProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The HiTechCloud provider manages HiTechCloud services through the public " +
			"[User API](https://developers.hitechcloud.vn/user-api) (`https://api.hitechcloud.vn/api`), using the " +
			"official Go SDK. Authenticate with a **personal access token** (`hbuat_...`, recommended; create it in " +
			"my.hitechcloud.vn → API & MCP) or with username/password (JWT + refresh token). Set `ote = true` to work " +
			"against the OTE sandbox (`https://ote.hitechcloud.vn/api`), where every write is simulated and nothing is billed.",
		Attributes: map[string]schema.Attribute{
			"token": schema.StringAttribute{
				MarkdownDescription: "Personal access token (`hbuat_...`) or JWT access token. " +
					"May also be provided via the `" + EnvToken + "` environment variable. Never logged.",
				Optional:  true,
				Sensitive: true,
			},
			"refresh_token": schema.StringAttribute{
				MarkdownDescription: "Refresh token for a JWT access token (renewed automatically on 401 via `POST /token`). " +
					"Not needed with a personal access token. Env: `" + EnvRefresh + "`.",
				Optional:  true,
				Sensitive: true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Account e-mail for `POST /login` when no token is set. Env: `" + EnvUsername + "`. " +
					"Login is rate limited (about 10 attempts per 30 minutes): prefer a token in CI.",
				Optional: true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Account password for `POST /login`. Env: `" + EnvPassword + "`.",
				Optional:            true,
				Sensitive:           true,
			},
			"base_url": schema.StringAttribute{
				MarkdownDescription: "User API base URL or preset: `production` (default, `https://api.hitechcloud.vn/api`) " +
					"or `ote` (`https://ote.hitechcloud.vn/api`). `/api` is appended when missing. Env: `" + EnvBaseURL + "`.",
				Optional: true,
			},
			"ote": schema.BoolAttribute{
				MarkdownDescription: "Use the OTE sandbox. When `base_url` is also set it must point at the OTE host. Env: `" + EnvOTE + "=true`.",
				Optional:            true,
			},
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "Deprecated alias of `base_url` (kept for 1.x configurations). Env: `" + EnvEndpoint + "`.",
				Optional:            true,
				DeprecationMessage:  "Use base_url instead.",
			},
			"request_timeout": schema.StringAttribute{
				MarkdownDescription: "Per-request timeout as a Go duration (e.g. `60s`, `2m`). Defaults to `60s`. Env: `" + EnvTimeout + "`.",
				Optional:            true,
			},
			"max_retries": schema.Int64Attribute{
				MarkdownDescription: "Retries for rate-limited (429, honouring `Retry-After`) and transient GET failures. " +
					"Writes are never retried on 5xx, so orders are not duplicated. Defaults to `3`; `0` disables. Env: `" + EnvMaxRetries + "`.",
				Optional: true,
			},
		},
	}
}

func pickString(v types.String, env string) string {
	if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		return v.ValueString()
	}
	return os.Getenv(env)
}

func (p *hiTechCloudProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	token := pickString(data.Token, EnvToken)
	refreshToken := pickString(data.RefreshToken, EnvRefresh)
	username := pickString(data.Username, EnvUsername)
	password := pickString(data.Password, EnvPassword)

	baseURL := pickString(data.BaseURL, EnvBaseURL)
	if baseURL == "" {
		baseURL = pickString(data.Endpoint, EnvEndpoint)
	}
	ote := false
	if !data.OTE.IsNull() && !data.OTE.IsUnknown() {
		ote = data.OTE.ValueBool()
	} else if v := os.Getenv(EnvOTE); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("ote"), "Invalid "+EnvOTE, err.Error())
			return
		}
		ote = b
	}
	if ote {
		if baseURL == "" {
			baseURL = client.OTEEndpoint
		} else if !client.IsOTE(baseURL) {
			resp.Diagnostics.AddAttributeError(path.Root("base_url"), "base_url is not the OTE sandbox",
				fmt.Sprintf("ote = true but base_url %q does not point at ote.hitechcloud.vn. Remove base_url or set ote = false.", baseURL))
			return
		}
	}
	if baseURL == "" {
		baseURL = client.DefaultEndpoint
	}

	timeout := 60 * time.Second
	if v := pickString(data.Timeout, EnvTimeout); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("request_timeout"), "Invalid request_timeout",
				fmt.Sprintf("Could not parse %q as duration: %s", v, err))
			return
		}
		timeout = d
	}

	retries := client.DefaultMaxRetries
	if !data.MaxRetries.IsNull() && !data.MaxRetries.IsUnknown() {
		retries = int(data.MaxRetries.ValueInt64())
	} else if v := os.Getenv(EnvMaxRetries); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("max_retries"), "Invalid "+EnvMaxRetries, err.Error())
			return
		}
		retries = n
	}
	if retries == 0 {
		retries = -1 // client: negative disables, zero means default
	}

	cli, err := client.New(client.Config{
		Endpoint:     baseURL,
		Token:        token,
		RefreshToken: refreshToken,
		Timeout:      timeout,
		MaxRetries:   retries,
		UserAgent:    "terraform-provider-hitechcloud/" + p.version,
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create HiTechCloud client", err.Error())
		return
	}

	if token == "" {
		if username == "" || password == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("token"),
				"Missing HiTechCloud API credentials",
				"Provide a personal access token (token / "+EnvToken+"), or username and password ("+EnvUsername+
					"/"+EnvPassword+") to log in via POST /login.",
			)
			return
		}
		if _, err := cli.Login(ctx, username, password); err != nil {
			resp.Diagnostics.AddError("HiTechCloud login failed", err.Error())
			return
		}
	}

	resp.ResourceData = cli
	resp.DataSourceData = cli
}

func (p *hiTechCloudProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		vaccount.AccountDataSource,
		vaccount.ContactsDataSource,
		vaccount.AccountLogsDataSource,
		vaccount.LocationsDataSource,
		vaccount.MFAStatusDataSource,
		vserver.ServicesDataSource,
		vserver.ServiceDataSource,
		vserver.PVEDataSource,
		vserver.IPAMDataSource,
		vserver.ServerStockDataSource,
		vserver.ServiceResourcesDataSource,
		vbilling.InvoicesDataSource,
		vbilling.PaymentMethodsDataSource,
		vbilling.ProductsDataSource,
		vbilling.CertificatesDataSource,
		vbilling.WillExpiredDataSource,
		vbilling.ProductConfigDataSource,
		vdomain.DomainsDataSource,
		vdomain.DomainDataSource,
		vdomain.DomainTLDsDataSource,
		vdomain.DNSSECKeysDataSource,
		vdomain.DomainContactDataSource,
		vdns.DNSZonesDataSource,
		vserver.VMsDataSource,
		vaifactory.AIInstanceTypesDataSource,
		vaifactory.AISSHKeysDataSource,
		vaifactory.AIVolumesDataSource,
		vaifactory.AIClusterTypesDataSource,
		vstorage.S3BucketsDataSource,
		vstorage.S3SubusersDataSource,
		vstorage.PBSDataSource,
		vstorage.S3ConnectionDataSource,
		vbilling.BalanceDataSource,
		vbilling.CategoriesDataSource,
		vbilling.PaymentFeesDataSource,
		vdomain.WhoisDataSource,
		vdomain.DomainDNSTypesDataSource,
		vdomain.DomainAvailabilityDataSource,
		vportal.URLShortenerLinksDataSource,
		vportal.PartnerDataSource,
		vportal.AffiliateDataSource,
		vportal.AffiliateAdvDataSource,
		vsupport.TicketsDataSource,
		vsupport.TicketDepartmentsDataSource,
		vsupport.NotificationsDataSource,
		vsupport.StatusesDataSource,
		vsupport.NewsDataSource,
		vcatalog.InvoiceDataSource,
		vcatalog.SubcategoriesDataSource,
		vcatalog.ProductDataSource,
		vcatalog.OrderQuoteDataSource,
		vcatalog.ProductGroupsDataSource,
		vcatalog.GroupServicesDataSource,
		vcatalog.ServiceMethodsDataSource,
		vcatalog.ServerPowerDataSource,
		vcatalog.LicenseDataSource,
		vcatalog.CertificateDataSource,
		vcatalog.SSLProductsDataSource,
		vcatalog.S3CredentialsDataSource,
		vcatalog.CloudnsZonesDataSource,
		vcatalog.CloudnsRecordsDataSource,
	}
}

func (p *hiTechCloudProvider) Resources(_ context.Context) []func() resource.Resource {
	return append(vorder.Factories(), []func() resource.Resource{
		vdomain.DomainResource,
		vssl.SSLCertificateResource,
		vstorage.S3AccessKeyResource,
		vserver.PVESnapshotResource,
		vdns.CloudnsRecordResource,
		vdns.DNSZoneResource,
		vdns.DNSRecordResource,
		vdns.DomainDNSRecordResource,
		vdomain.DomainSettingsResource,
		vserver.VMResource,
		vserver.VMInterfaceResource,
		vserver.VMFirewallRuleResource,
		vserver.ServiceIPResource,
		vaifactory.AIInstanceResource,
		vaifactory.AISSHKeyResource,
		vaifactory.AIVolumeResource,
		vaifactory.AITemplateResource,
		vaifactory.AIClusterResource,
		vstorage.S3BucketResource,
		vstorage.S3SubuserResource,
		vportal.URLShortenerLinkResource,
		vaccount.ContactResource,
		vsupport.TicketResource,
		vserver.RDNSResource,
		vdomain.DNSSECKeyResource,
		vdomain.EmailForwardingResource,
		vdomain.DomainForwardingResource,
		vdomain.DomainContactResource,
		vbilling.ServiceAutoRenewResource,
		vserver.VMSnapshotResource,
		vserver.VMRDNSResource,
		vserver.PVERDNSResource,
		vserver.IPAMRDNSResource,
		vserver.PVEBackupResource,
		vserver.PMGDomainResource,
		vserver.ServiceLabelResource,
		vserver.ServiceBillingCycleResource,
		vportal.PartnerLeadResource,
		vportal.PartnerPayoutResource,
		vportal.AffiliateVoucherResource,
	}...)
}
