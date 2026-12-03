package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type nameLookupAPI interface {
	FindNetworkID(ctx context.Context, name string) (string, error)
	FindPortProfileID(ctx context.Context, name string) (string, error)
	FindIPGroupID(ctx context.Context, name string) (string, error)
	FindWLANGroupID(ctx context.Context, name string) (string, error)
	FindRateLimitProfileID(ctx context.Context, name string) (string, error)
	FindRadiusProfileID(ctx context.Context, name string) (string, error)
	FindCertificateID(ctx context.Context, name string) (string, error)
}

type idLookup func(ctx context.Context, name string) (string, error)

// nameLookupDataSource finds the id of one kind of object by its name.
type nameLookupDataSource struct {
	typeSuffix string
	kind       string
	chooseFind func(api nameLookupAPI) idLookup
	find       idLookup
}

type nameLookupModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func NewNetworkDataSource() datasource.DataSource {
	return &nameLookupDataSource{
		typeSuffix: "_network", kind: "network",
		chooseFind: func(api nameLookupAPI) idLookup { return api.FindNetworkID },
	}
}

func NewPortProfileDataSource() datasource.DataSource {
	return &nameLookupDataSource{
		typeSuffix: "_port_profile", kind: "port profile",
		chooseFind: func(api nameLookupAPI) idLookup { return api.FindPortProfileID },
	}
}

func NewIPGroupDataSource() datasource.DataSource {
	return &nameLookupDataSource{
		typeSuffix: "_ip_group", kind: "IP group",
		chooseFind: func(api nameLookupAPI) idLookup { return api.FindIPGroupID },
	}
}

func NewWLANGroupDataSource() datasource.DataSource {
	return &nameLookupDataSource{
		typeSuffix: "_wlan_group", kind: "WLAN group",
		chooseFind: func(api nameLookupAPI) idLookup { return api.FindWLANGroupID },
	}
}

func NewRateLimitProfileDataSource() datasource.DataSource {
	return &nameLookupDataSource{
		typeSuffix: "_rate_limit_profile", kind: "rate limit profile",
		chooseFind: func(api nameLookupAPI) idLookup { return api.FindRateLimitProfileID },
	}
}

func NewRadiusProfileDataSource() datasource.DataSource {
	return &nameLookupDataSource{
		typeSuffix: "_radius_profile", kind: "RADIUS profile",
		chooseFind: func(api nameLookupAPI) idLookup { return api.FindRadiusProfileID },
	}
}

func NewCertificateDataSource() datasource.DataSource {
	return &nameLookupDataSource{
		typeSuffix: "_certificate", kind: "certificate",
		chooseFind: func(api nameLookupAPI) idLookup { return api.FindCertificateID },
	}
}

func (d *nameLookupDataSource) Metadata(_ context.Context, request datasource.MetadataRequest, response *datasource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + d.typeSuffix
}

func (d *nameLookupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, response *datasource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: fmt.Sprintf("Finds a %s by name, so its id does not have to be copied by hand.", d.kind),
		Attributes: map[string]schema.Attribute{
			"id":   schema.StringAttribute{Computed: true},
			"name": schema.StringAttribute{Required: true},
		},
	}
}

func (d *nameLookupDataSource) Configure(_ context.Context, request datasource.ConfigureRequest, response *datasource.ConfigureResponse) {
	if api, isConfigured := configureAPI[nameLookupAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		d.find = d.chooseFind(api)
	}
}

func (d *nameLookupDataSource) Read(ctx context.Context, request datasource.ReadRequest, response *datasource.ReadResponse) {
	var model nameLookupModel
	response.Diagnostics.Append(request.Config.Get(ctx, &model)...)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := d.find(ctx, model.Name.ValueString())
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("Cannot find %s %q", d.kind, model.Name.ValueString()), err.Error())
		return
	}
	model.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, model)...)
}
