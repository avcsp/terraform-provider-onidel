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

var _ provider.Provider = &onidelProvider{}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &onidelProvider{version: version}
	}
}

type onidelProvider struct {
	version string
}

type onidelProviderModel struct {
	APIKey  types.String `tfsdk:"api_key"`
	BaseURL types.String `tfsdk:"base_url"`
}

func (p *onidelProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "onidel"
	resp.Version = p.version
}

func (p *onidelProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with the Onidel Cloud API.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Onidel API token. Falls back to the ONIDEL_API_KEY environment variable.",
			},
			"base_url": schema.StringAttribute{
				Optional:    true,
				Description: "Onidel API base URL. Defaults to https://api.cloud.onidel.com.",
			},
		},
	}
}

func (p *onidelProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data onidelProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := data.APIKey.ValueString()
	if apiKey == "" {
		apiKey = os.Getenv("ONIDEL_API_KEY")
	}
	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing API Key",
			"Set the api_key provider attribute or the ONIDEL_API_KEY environment variable.",
		)
		return
	}

	baseURL := data.BaseURL.ValueString()

	c := newClient(baseURL, apiKey)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *onidelProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewVPCResource,
		NewSSHKeyResource,
		NewFirewallGroupResource,
		NewFirewallRuleResource,
		NewStartupScriptResource,
		NewVMResource,
	}
}

func (p *onidelProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}
