package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

type dhcpReservationAPI interface {
	CreateDHCPReservation(ctx context.Context, reservation omada.DHCPReservation) error
	GetDHCPReservation(ctx context.Context, mac string) (omada.DHCPReservation, error)
	UpdateDHCPReservation(ctx context.Context, reservation omada.DHCPReservation) error
	DeleteDHCPReservation(ctx context.Context, mac string) error
}

type dhcpReservationResource struct {
	api dhcpReservationAPI
}

type dhcpReservationModel struct {
	MAC         types.String `tfsdk:"mac"`
	IPAddress   types.String `tfsdk:"ip_address"`
	NetworkID   types.String `tfsdk:"network_id"`
	Description types.String `tfsdk:"description"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

func NewDHCPReservationResource() resource.Resource {
	return &dhcpReservationResource{}
}

func (r *dhcpReservationResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_dhcp_reservation"
}

func (r *dhcpReservationResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A fixed IP address that the gateway's DHCP server hands to one MAC address. The MAC address is the id.",
		Attributes: map[string]schema.Attribute{
			"mac": schema.StringAttribute{
				Required:      true,
				Description:   "MAC address, upper case with dashes, for example AA-BB-CC-DD-EE-FF.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ip_address": schema.StringAttribute{Required: true},
			"network_id": schema.StringAttribute{Required: true, Description: "Id of the omada_network the address belongs to."},
			"description": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(""),
			},
			"enabled": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		},
	}
}

func (r *dhcpReservationResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[dhcpReservationAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *dhcpReservationResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan dhcpReservationModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.CreateDHCPReservation(ctx, reservationFromModel(plan)); err != nil {
		response.Diagnostics.AddError("Cannot create DHCP reservation", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *dhcpReservationResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state dhcpReservationModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	reservation, err := r.api.GetDHCPReservation(ctx, state.MAC.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read DHCP reservation", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromReservation(reservation))...)
}

func (r *dhcpReservationResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan dhcpReservationModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateDHCPReservation(ctx, reservationFromModel(plan)); err != nil {
		response.Diagnostics.AddError("Cannot update DHCP reservation", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *dhcpReservationResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state dhcpReservationModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteDHCPReservation(ctx, state.MAC.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete DHCP reservation", err.Error())
	}
}

func (r *dhcpReservationResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("mac"), request, response)
}

func reservationFromModel(model dhcpReservationModel) omada.DHCPReservation {
	return omada.DHCPReservation{
		MAC:         model.MAC.ValueString(),
		IPAddress:   model.IPAddress.ValueString(),
		NetworkID:   model.NetworkID.ValueString(),
		Description: model.Description.ValueString(),
		Enabled:     model.Enabled.ValueBool(),
	}
}

func modelFromReservation(reservation omada.DHCPReservation) dhcpReservationModel {
	return dhcpReservationModel{
		MAC:         types.StringValue(reservation.MAC),
		IPAddress:   types.StringValue(reservation.IPAddress),
		NetworkID:   types.StringValue(reservation.NetworkID),
		Description: types.StringValue(reservation.Description),
		Enabled:     types.BoolValue(reservation.Enabled),
	}
}
