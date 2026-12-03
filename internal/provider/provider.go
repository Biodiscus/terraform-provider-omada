package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/Biodiscus/terraform-provider-omada/internal/omada"
)

const (
	urlEnvironmentVariable      = "OMADA_URL"
	usernameEnvironmentVariable = "OMADA_USERNAME"
	passwordEnvironmentVariable = "OMADA_PASSWORD"
	siteEnvironmentVariable     = "OMADA_SITE"
)

type omadaProvider struct {
	version string
}

type omadaProviderModel struct {
	URL                types.String `tfsdk:"url"`
	Username           types.String `tfsdk:"username"`
	Password           types.String `tfsdk:"password"`
	Site               types.String `tfsdk:"site"`
	InsecureSkipVerify types.Bool   `tfsdk:"insecure_skip_verify"`
}

func New(version string) provider.Provider {
	return &omadaProvider{version: version}
}

func (p *omadaProvider) Metadata(_ context.Context, _ provider.MetadataRequest, response *provider.MetadataResponse) {
	response.TypeName = "omada"
	response.Version = p.version
}

func (p *omadaProvider) Schema(_ context.Context, _ provider.SchemaRequest, response *provider.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "Manage a TP-Link Omada controller.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				Optional:    true,
				Description: "Base URL of the Omada controller, for example https://omada.example.com. Use the web UI port (443 on a hardware controller, 8043 on a software controller). Defaults to the " + urlEnvironmentVariable + " environment variable.",
			},
			"username": schema.StringAttribute{
				Optional:    true,
				Description: "Omada controller user name. Defaults to the " + usernameEnvironmentVariable + " environment variable.",
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Omada controller password. Defaults to the " + passwordEnvironmentVariable + " environment variable.",
			},
			"site": schema.StringAttribute{
				Optional:    true,
				Description: "Name of the site to manage, for example Default. Defaults to the " + siteEnvironmentVariable + " environment variable.",
			},
			"insecure_skip_verify": schema.BoolAttribute{
				Optional:    true,
				Description: "Skip TLS certificate verification. Controllers use a self-signed certificate by default.",
			},
		},
	}
}

func (p *omadaProvider) Configure(ctx context.Context, request provider.ConfigureRequest, response *provider.ConfigureResponse) {
	var model omadaProviderModel
	response.Diagnostics.Append(request.Config.Get(ctx, &model)...)
	if response.Diagnostics.HasError() {
		return
	}

	config := omada.Config{
		URL:                valueOrEnvironment(model.URL, urlEnvironmentVariable),
		Username:           valueOrEnvironment(model.Username, usernameEnvironmentVariable),
		Password:           valueOrEnvironment(model.Password, passwordEnvironmentVariable),
		Site:               valueOrEnvironment(model.Site, siteEnvironmentVariable),
		InsecureSkipVerify: model.InsecureSkipVerify.ValueBool(),
	}
	if !isComplete(config) {
		response.Diagnostics.AddError("Missing provider configuration",
			"url, username, password and site must be set in the provider block or through the "+
				urlEnvironmentVariable+", "+usernameEnvironmentVariable+", "+passwordEnvironmentVariable+" and "+siteEnvironmentVariable+" environment variables.")
		return
	}

	client, err := omada.NewClient(ctx, config)
	if err != nil {
		response.Diagnostics.AddError("Cannot connect to the Omada controller", err.Error())
		return
	}
	response.ResourceData = client
	response.DataSourceData = client
}

func (p *omadaProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewNetworkResource,
		NewDHCPReservationResource,
		NewStaticRouteResource,
		NewPortProfileResource,
		NewIPGroupResource,
		NewFirewallACLResource,
		NewSwitchACLResource,
		NewPortForwardResource,
		NewRateLimitProfileResource,
		NewWLANGroupResource,
		NewRadiusProfileResource,
		NewSSIDResource,
		NewTimeRangeResource,
		NewCertificateResource,
	}
}

func (p *omadaProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewNetworkDataSource,
		NewPortProfileDataSource,
		NewIPGroupDataSource,
		NewWLANGroupDataSource,
		NewRateLimitProfileDataSource,
		NewRadiusProfileDataSource,
		NewCertificateDataSource,
	}
}

func valueOrEnvironment(value types.String, environmentVariable string) string {
	if value.IsNull() {
		return os.Getenv(environmentVariable)
	}
	return value.ValueString()
}

func isComplete(config omada.Config) bool {
	return config.URL != "" && config.Username != "" && config.Password != "" && config.Site != ""
}
