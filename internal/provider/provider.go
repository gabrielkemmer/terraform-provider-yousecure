package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &YouSecureProvider{}

type YouSecureProvider struct {
	version string
}

type YouSecureProviderModel struct {
	Token   types.String `tfsdk:"token"`
	BaseURL types.String `tfsdk:"base_url"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &YouSecureProvider{version: version}
	}
}

func (p *YouSecureProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "yousecure"
	resp.Version = p.version
}

func (p *YouSecureProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Official Terraform Provider for Host You Secure (Cloud Firewall, Managed DBaaS, Private VPC, and S3 IAM).",
		Attributes: map[string]schema.Attribute{
			"token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Cloud API v1 Bearer token (ysk_cloud_...). Can also be set via YOUSECURES_TOKEN.",
			},
			"base_url": schema.StringAttribute{
				Optional:    true,
				Description: "API base URL (defaults to https://yousecure.io).",
			},
		},
	}
}

func (p *YouSecureProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg YouSecureProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	token := os.Getenv("YOUSECURES_TOKEN")
	if !cfg.Token.IsNull() && cfg.Token.ValueString() != "" {
		token = cfg.Token.ValueString()
	}
	if token == "" {
		resp.Diagnostics.AddError(
			"Missing YouSecure API Token",
			"Configure `token` in the provider block or set the `YOUSECURES_TOKEN` environment variable.",
		)
		return
	}

	baseURL := os.Getenv("YOUSECURES_API_URL")
	if !cfg.BaseURL.IsNull() && cfg.BaseURL.ValueString() != "" {
		baseURL = cfg.BaseURL.ValueString()
	}

	client := NewAPIClient(baseURL, token)
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *YouSecureProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewFirewallRuleResource,
		NewDatabaseResource,
		NewVPCResource,
		NewS3IAMKeyResource,
	}
}

func (p *YouSecureProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}
