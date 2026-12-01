package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

const (
	vlanOnlyPurpose    = "vlan"
	interfacePurpose   = "interface"
	defaultLeaseMinute = 120
)

type networkAPI interface {
	CreateNetwork(ctx context.Context, network omada.Network) (string, error)
	GetNetwork(ctx context.Context, id string) (omada.Network, error)
	UpdateNetwork(ctx context.Context, id string, network omada.Network) error
	DeleteNetwork(ctx context.Context, id string) error
}

type networkResource struct {
	api networkAPI
}

type networkModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Purpose       types.String `tfsdk:"purpose"`
	VLAN          types.Int64  `tfsdk:"vlan"`
	GatewaySubnet types.String `tfsdk:"gateway_subnet"`
	InterfaceIDs  types.Set    `tfsdk:"interface_ids"`
	IGMPSnooping  types.Bool   `tfsdk:"igmp_snooping"`
	DHCP          *dhcpModel   `tfsdk:"dhcp"`
}

type dhcpModel struct {
	Enabled      types.Bool     `tfsdk:"enabled"`
	RangeStart   types.String   `tfsdk:"range_start"`
	RangeEnd     types.String   `tfsdk:"range_end"`
	LeaseMinutes types.Int64    `tfsdk:"lease_minutes"`
	DNSServers   []types.String `tfsdk:"dns_servers"`
}

func NewNetworkResource() resource.Resource {
	return &networkResource{}
}

func (r *networkResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_network"
}

func (r *networkResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A LAN or VLAN network. Purpose \"interface\" is a routed LAN on the gateway, \"vlan\" is a VLAN without a gateway interface.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true},
			"purpose": schema.StringAttribute{
				Required:      true,
				Description:   "Either \"interface\" or \"vlan\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"vlan": schema.Int64Attribute{Required: true, Description: "VLAN id, 1 to 4090."},
			"gateway_subnet": schema.StringAttribute{
				Optional:    true,
				Description: "Gateway address and prefix, for example 192.168.4.1/24. Only for purpose \"interface\".",
			},
			"interface_ids": schema.SetAttribute{
				Optional:      true,
				Computed:      true,
				ElementType:   types.StringType,
				Description:   "Gateway ports the network is attached to, as reported by the controller. Required for purpose \"interface\".",
				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
			"igmp_snooping": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"dhcp": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "DHCP server settings. Required for purpose \"interface\", not allowed for \"vlan\".",
				Attributes: map[string]schema.Attribute{
					"enabled":     schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
					"range_start": schema.StringAttribute{Required: true},
					"range_end":   schema.StringAttribute{Required: true},
					"lease_minutes": schema.Int64Attribute{
						Optional: true, Computed: true, Default: int64default.StaticInt64(defaultLeaseMinute),
					},
					"dns_servers": schema.ListAttribute{
						Optional:    true,
						ElementType: types.StringType,
						Description: "One or two DNS servers handed out to clients. Leave out to use the gateway's automatic DNS.",
					},
				},
			},
		},
	}
}

func (r *networkResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[networkAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *networkResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan networkModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}
	response.Diagnostics.Append(validateNetworkPurpose(plan)...)
	network := networkFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateNetwork(ctx, network)
	if err != nil {
		response.Diagnostics.AddError("Cannot create network", err.Error())
		return
	}
	r.saveNetwork(ctx, id, &response.State, &response.Diagnostics)
}

func (r *networkResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state networkModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	network, err := r.api.GetNetwork(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read network", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromNetwork(network, &response.Diagnostics))...)
}

func (r *networkResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state networkModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	response.Diagnostics.Append(validateNetworkPurpose(plan)...)
	network := networkFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateNetwork(ctx, state.ID.ValueString(), network); err != nil {
		response.Diagnostics.AddError("Cannot update network", err.Error())
		return
	}
	r.saveNetwork(ctx, state.ID.ValueString(), &response.State, &response.Diagnostics)
}

func (r *networkResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state networkModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteNetwork(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete network", err.Error())
	}
}

func (r *networkResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

// saveNetwork stores what the controller reports, so values it fills in (such as interface ids) become known.
func (r *networkResource) saveNetwork(ctx context.Context, id string, state resourceState, diagnostics *diag.Diagnostics) {
	network, err := r.api.GetNetwork(ctx, id)
	if err != nil {
		diagnostics.AddError("Cannot read network after saving it", err.Error())
		return
	}
	diagnostics.Append(state.Set(ctx, modelFromNetwork(network, diagnostics))...)
}

func validateNetworkPurpose(plan networkModel) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	switch plan.Purpose.ValueString() {
	case interfacePurpose:
		if plan.DHCP == nil {
			diagnostics.AddAttributeError(path.Root("dhcp"), "Missing dhcp settings", "A network with purpose \"interface\" needs a dhcp block.")
		}
	case vlanOnlyPurpose:
		if plan.DHCP != nil {
			diagnostics.AddAttributeError(path.Root("dhcp"), "Unexpected dhcp settings", "A network with purpose \"vlan\" has no DHCP server.")
		}
	default:
		diagnostics.AddAttributeError(path.Root("purpose"), "Invalid purpose",
			fmt.Sprintf("purpose must be %q or %q, got %q.", interfacePurpose, vlanOnlyPurpose, plan.Purpose.ValueString()))
	}
	return diagnostics
}

func networkFromModel(ctx context.Context, model networkModel, diagnostics *diag.Diagnostics) omada.Network {
	network := omada.Network{
		Name:          model.Name.ValueString(),
		Purpose:       model.Purpose.ValueString(),
		VLAN:          model.VLAN.ValueInt64(),
		GatewaySubnet: model.GatewaySubnet.ValueString(),
		IGMPSnooping:  model.IGMPSnooping.ValueBool(),
	}
	if !model.InterfaceIDs.IsUnknown() {
		network.InterfaceIDs = stringsFromSet(ctx, model.InterfaceIDs, diagnostics)
	}
	if model.DHCP != nil {
		network.DHCP = dhcpSettingsFromModel(*model.DHCP)
	}
	return network
}

func dhcpSettingsFromModel(model dhcpModel) *omada.DHCPSettings {
	settings := &omada.DHCPSettings{
		Enabled:      model.Enabled.ValueBool(),
		RangeStart:   model.RangeStart.ValueString(),
		RangeEnd:     model.RangeEnd.ValueString(),
		RangePool:    []omada.AddressPool{{Start: model.RangeStart.ValueString(), End: model.RangeEnd.ValueString()}},
		DNSMode:      omada.DNSModeAutomatic,
		LeaseMinutes: model.LeaseMinutes.ValueInt64(),
	}
	if len(model.DNSServers) > 0 {
		settings.DNSMode = omada.DNSModeManual
		settings.PrimaryDNS = model.DNSServers[0].ValueString()
	}
	if len(model.DNSServers) > 1 {
		settings.SecondaryDNS = model.DNSServers[1].ValueString()
	}
	return settings
}

func modelFromNetwork(network omada.Network, diagnostics *diag.Diagnostics) networkModel {
	model := networkModel{
		ID:            types.StringValue(network.ID),
		Name:          types.StringValue(network.Name),
		Purpose:       types.StringValue(network.Purpose),
		VLAN:          types.Int64Value(network.VLAN),
		GatewaySubnet: stringOrNull(network.GatewaySubnet),
		InterfaceIDs:  setFromStrings(network.InterfaceIDs, diagnostics),
		IGMPSnooping:  types.BoolValue(network.IGMPSnooping),
	}
	if network.DHCP != nil {
		model.DHCP = dhcpModelFromSettings(*network.DHCP)
	}
	return model
}

func dhcpModelFromSettings(settings omada.DHCPSettings) *dhcpModel {
	model := &dhcpModel{
		Enabled:      types.BoolValue(settings.Enabled),
		RangeStart:   types.StringValue(settings.RangeStart),
		RangeEnd:     types.StringValue(settings.RangeEnd),
		LeaseMinutes: types.Int64Value(settings.LeaseMinutes),
	}
	if settings.DNSMode != omada.DNSModeManual {
		return model
	}
	model.DNSServers = append(model.DNSServers, types.StringValue(settings.PrimaryDNS))
	if settings.SecondaryDNS != "" {
		model.DNSServers = append(model.DNSServers, types.StringValue(settings.SecondaryDNS))
	}
	return model
}
