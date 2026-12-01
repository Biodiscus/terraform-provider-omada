package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type omadaProvider struct {
	version string
}

type omadaProviderModel struct {
	URL      types.String `tfsdk:"url"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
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
				Required:    true,
				Description: "Base URL of the Omada controller, for example https://omada.example.com:8043.",
			},
			"username": schema.StringAttribute{
				Required:    true,
				Description: "Omada controller user name.",
			},
			"password": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "Omada controller password.",
			},
		},
	}
}

func (p *omadaProvider) Configure(ctx context.Context, request provider.ConfigureRequest, response *provider.ConfigureResponse) {
	var model omadaProviderModel
	response.Diagnostics.Append(request.Config.Get(ctx, &model)...)
}

func (p *omadaProvider) Resources(_ context.Context) []func() resource.Resource {
	return nil
}

func (p *omadaProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
