package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

const (
	allProtocolsName = "all"
	tcpProtocolName  = "tcp"
	udpProtocolName  = "udp"
)

type portForwardAPI interface {
	CreatePortForward(ctx context.Context, forward omada.PortForward) (string, error)
	GetPortForward(ctx context.Context, id string) (omada.PortForward, error)
	UpdatePortForward(ctx context.Context, id string, forward omada.PortForward) error
	DeletePortForward(ctx context.Context, id string) error
}

type portForwardResource struct {
	api portForwardAPI
}

type portForwardModel struct {
	ID               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	Enabled          types.Bool   `tfsdk:"enabled"`
	LimitedAddresses types.Set    `tfsdk:"limited_addresses"`
	ExternalPort     types.String `tfsdk:"external_port"`
	ForwardIP        types.String `tfsdk:"forward_ip"`
	ForwardPort      types.String `tfsdk:"forward_port"`
	Protocol         types.String `tfsdk:"protocol"`
	WANPortIDs       types.Set    `tfsdk:"wan_port_ids"`
}

func NewPortForwardResource() resource.Resource {
	return &portForwardResource{}
}

func (r *portForwardResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_port_forward"
}

func (r *portForwardResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A port forward from the gateway's WAN ports to a host on the LAN. Not covered: DMZ forwards.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":    schema.StringAttribute{Required: true, Description: "Unique within the site."},
			"enabled": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"limited_addresses": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Default:     setdefault.StaticValue(emptyStringSet()),
				Description: "Source addresses or subnets that may use the forward. Empty means any address.",
			},
			"external_port": schema.StringAttribute{Required: true, Description: "A port or a range, for example 443 or 5000-5010."},
			"forward_ip":    schema.StringAttribute{Required: true, Description: "IP address of the LAN host."},
			"forward_port":  schema.StringAttribute{Required: true, Description: "A port or a range on the LAN host."},
			"protocol": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(allProtocolsName),
				Description: "One of \"" + allProtocolsName + "\", \"" + tcpProtocolName + "\" or \"" + udpProtocolName + "\".",
			},
			"wan_port_ids": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "Ids of the WAN ports the forward applies to.",
			},
		},
	}
}

func (r *portForwardResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[portForwardAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *portForwardResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan portForwardModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	forward := forwardFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreatePortForward(ctx, forward)
	if err != nil {
		response.Diagnostics.AddError("Cannot create port forward", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *portForwardResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state portForwardModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	forward, err := r.api.GetPortForward(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read port forward", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromForward(forward, &response.Diagnostics))...)
}

func (r *portForwardResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state portForwardModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	forward := forwardFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdatePortForward(ctx, state.ID.ValueString(), forward); err != nil {
		response.Diagnostics.AddError("Cannot update port forward", err.Error())
		return
	}
	plan.ID = state.ID
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *portForwardResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state portForwardModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeletePortForward(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete port forward", err.Error())
	}
}

func (r *portForwardResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

func forwardFromModel(ctx context.Context, model portForwardModel, diagnostics *diag.Diagnostics) omada.PortForward {
	limitedAddresses := stringsFromSet(ctx, model.LimitedAddresses, diagnostics)

	source := int64(omada.AnyAddressSource)
	if len(limitedAddresses) > 0 {
		source = omada.LimitedAddressSource
	}

	return omada.PortForward{
		Name:             model.Name.ValueString(),
		Enabled:          model.Enabled.ValueBool(),
		Source:           source,
		LimitedAddresses: limitedAddresses,
		ExternalPort:     model.ExternalPort.ValueString(),
		ForwardIP:        model.ForwardIP.ValueString(),
		ForwardPort:      model.ForwardPort.ValueString(),
		Protocol:         forwardProtocolNumber(model.Protocol.ValueString(), diagnostics),
		WANPortIDs:       stringsFromSet(ctx, model.WANPortIDs, diagnostics),
	}
}

func forwardProtocolNumber(name string, diagnostics *diag.Diagnostics) int64 {
	switch name {
	case allProtocolsName:
		return omada.AllProtocolsForwarded
	case tcpProtocolName:
		return omada.TCPForwarded
	case udpProtocolName:
		return omada.UDPForwarded
	}
	diagnostics.AddAttributeError(path.Root("protocol"), "Invalid protocol",
		fmt.Sprintf("protocol must be %q, %q or %q, got %q.", allProtocolsName, tcpProtocolName, udpProtocolName, name))
	return 0
}

func modelFromForward(forward omada.PortForward, diagnostics *diag.Diagnostics) portForwardModel {
	return portForwardModel{
		ID:               types.StringValue(forward.ID),
		Name:             types.StringValue(forward.Name),
		Enabled:          types.BoolValue(forward.Enabled),
		LimitedAddresses: setFromStrings(forward.LimitedAddresses, diagnostics),
		ExternalPort:     types.StringValue(forward.ExternalPort),
		ForwardIP:        types.StringValue(forward.ForwardIP),
		ForwardPort:      types.StringValue(forward.ForwardPort),
		Protocol:         types.StringValue(forwardProtocolName(forward.Protocol)),
		WANPortIDs:       setFromStrings(forward.WANPortIDs, diagnostics),
	}
}

func forwardProtocolName(number int64) string {
	switch number {
	case omada.TCPForwarded:
		return tcpProtocolName
	case omada.UDPForwarded:
		return udpProtocolName
	}
	return allProtocolsName
}
