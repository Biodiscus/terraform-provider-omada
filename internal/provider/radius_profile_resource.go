package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/Biodiscus/terraform-provider-omada/internal/omada"
)

const defaultRadiusPort = 1812

type radiusProfileAPI interface {
	CreateRadiusProfile(ctx context.Context, profile omada.RadiusProfile) (string, error)
	GetRadiusProfile(ctx context.Context, id string) (omada.RadiusProfile, error)
	UpdateRadiusProfile(ctx context.Context, id string, profile omada.RadiusProfile) error
	DeleteRadiusProfile(ctx context.Context, id string) error
}

type radiusProfileResource struct {
	api radiusProfileAPI
}

type radiusProfileModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	ServerHost     types.String `tfsdk:"server_host"`
	ServerPort     types.Int64  `tfsdk:"server_port"`
	SharedSecret   types.String `tfsdk:"shared_secret"`
	VLANAssignment types.Bool   `tfsdk:"vlan_assignment"`

	RadSecEnabled       types.Bool   `tfsdk:"radsec_enabled"`
	CACertificateID     types.String `tfsdk:"radsec_ca_certificate_id"`
	ClientCertificateID types.String `tfsdk:"radsec_client_certificate_id"`
}

func NewRadiusProfileResource() resource.Resource {
	return &radiusProfileResource{}
}

func (r *radiusProfileResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_radius_profile"
}

func (r *radiusProfileResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A RADIUS profile with one authentication server, for WPA-Enterprise SSIDs. Accounting, RadSec, CoA and proxy " +
			"settings are not managed, and an existing profile keeps them.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":        schema.StringAttribute{Required: true},
			"server_host": schema.StringAttribute{Required: true, Description: "IP address or host name of the authentication server."},
			"server_port": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(defaultRadiusPort)},
			"shared_secret": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "The controller does not return the secret reliably, so a change made outside OpenTofu is not detected.",
			},
			"vlan_assignment": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"radsec_enabled":  schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
			"radsec_ca_certificate_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "ID of the certificate profile with the CA that verifies the RADIUS server. Needs Omada Controller 6.1 or newer.",
			},
			"radsec_client_certificate_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "ID of the certificate profile with the client certificate the access points identify with.",
			},
		},
	}
}

func (r *radiusProfileResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[radiusProfileAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *radiusProfileResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan radiusProfileModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateRadiusProfile(ctx, radiusProfileFromModel(plan))
	if err != nil {
		response.Diagnostics.AddError("Cannot create RADIUS profile", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *radiusProfileResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state radiusProfileModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	profile, err := r.api.GetRadiusProfile(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read RADIUS profile", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromRadiusProfile(profile, state.SharedSecret))...)
}

func (r *radiusProfileResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state radiusProfileModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateRadiusProfile(ctx, state.ID.ValueString(), radiusProfileFromModel(plan)); err != nil {
		response.Diagnostics.AddError("Cannot update RADIUS profile", err.Error())
		return
	}
	plan.ID = state.ID
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *radiusProfileResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state radiusProfileModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteRadiusProfile(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete RADIUS profile", err.Error())
	}
}

func (r *radiusProfileResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

func radiusProfileFromModel(model radiusProfileModel) omada.RadiusProfile {
	return omada.RadiusProfile{
		Name:           model.Name.ValueString(),
		VLANAssignment: model.VLANAssignment.ValueBool(),
		AuthenticationHost: omada.RadiusServer{
			Host:   model.ServerHost.ValueString(),
			Port:   model.ServerPort.ValueInt64(),
			Secret: model.SharedSecret.ValueString(),

			RadSecEnabled:       model.RadSecEnabled.ValueBool(),
			CACertificateID:     model.CACertificateID.ValueString(),
			ClientCertificateID: model.ClientCertificateID.ValueString(),
		},
	}
}

// The secret comes from the earlier state, because the controller may return it masked.
func modelFromRadiusProfile(profile omada.RadiusProfile, knownSecret types.String) radiusProfileModel {
	return radiusProfileModel{
		ID:             types.StringValue(profile.ID),
		Name:           types.StringValue(profile.Name),
		ServerHost:     types.StringValue(profile.AuthenticationHost.Host),
		ServerPort:     types.Int64Value(profile.AuthenticationHost.Port),
		SharedSecret:   knownSecret,
		VLANAssignment: types.BoolValue(profile.VLANAssignment),

		RadSecEnabled:       types.BoolValue(profile.AuthenticationHost.RadSecEnabled),
		CACertificateID:     types.StringValue(profile.AuthenticationHost.CACertificateID),
		ClientCertificateID: types.StringValue(profile.AuthenticationHost.ClientCertificateID),
	}
}
