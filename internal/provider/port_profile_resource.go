package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

const keepDevicePoESetting = 2

type portProfileAPI interface {
	CreatePortProfile(ctx context.Context, profile omada.PortProfile) (string, error)
	GetPortProfile(ctx context.Context, id string) (omada.PortProfile, error)
	UpdatePortProfile(ctx context.Context, id string, profile omada.PortProfile) error
	DeletePortProfile(ctx context.Context, id string) error
}

type portProfileResource struct {
	api portProfileAPI
}

type portProfileModel struct {
	ID                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	PoE                types.Int64  `tfsdk:"poe"`
	NativeNetworkID    types.String `tfsdk:"native_network_id"`
	TaggedNetworkIDs   types.Set    `tfsdk:"tagged_network_ids"`
	UntaggedNetworkIDs types.Set    `tfsdk:"untagged_network_ids"`
}

func NewPortProfileResource() resource.Resource {
	return &portProfileResource{}
}

func (r *portProfileResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_port_profile"
}

func (r *portProfileResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A switch port profile. Only custom profiles can be managed; the built-in ones cannot be changed.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true},
			"poe": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(keepDevicePoESetting),
				Description: "PoE mode: 0 off, 2 keep the device's own setting (the default). Other values are unverified.",
			},
			"native_network_id": schema.StringAttribute{Required: true, Description: "Id of the omada_network that untagged traffic belongs to."},
			"tagged_network_ids": schema.SetAttribute{
				Optional: true, Computed: true, ElementType: types.StringType, Default: setdefault.StaticValue(emptyStringSet()),
			},
			"untagged_network_ids": schema.SetAttribute{
				Optional: true, Computed: true, ElementType: types.StringType, Default: setdefault.StaticValue(emptyStringSet()),
			},
		},
	}
}

func (r *portProfileResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[portProfileAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *portProfileResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan portProfileModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreatePortProfile(ctx, profileFromModel(ctx, plan, &response.Diagnostics))
	if err != nil {
		response.Diagnostics.AddError("Cannot create port profile", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *portProfileResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state portProfileModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	profile, err := r.api.GetPortProfile(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read port profile", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromProfile(profile, &response.Diagnostics))...)
}

func (r *portProfileResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state portProfileModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdatePortProfile(ctx, state.ID.ValueString(), profileFromModel(ctx, plan, &response.Diagnostics)); err != nil {
		response.Diagnostics.AddError("Cannot update port profile", err.Error())
		return
	}
	plan.ID = state.ID
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *portProfileResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state portProfileModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeletePortProfile(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete port profile", err.Error())
	}
}

func (r *portProfileResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

func profileFromModel(ctx context.Context, model portProfileModel, diagnostics *diag.Diagnostics) omada.PortProfile {
	return omada.PortProfile{
		Name:               model.Name.ValueString(),
		PoE:                model.PoE.ValueInt64(),
		NativeNetworkID:    model.NativeNetworkID.ValueString(),
		TaggedNetworkIDs:   stringsFromSet(ctx, model.TaggedNetworkIDs, diagnostics),
		UntaggedNetworkIDs: stringsFromSet(ctx, model.UntaggedNetworkIDs, diagnostics),
	}
}

func modelFromProfile(profile omada.PortProfile, diagnostics *diag.Diagnostics) portProfileModel {
	return portProfileModel{
		ID:                 types.StringValue(profile.ID),
		Name:               types.StringValue(profile.Name),
		PoE:                types.Int64Value(profile.PoE),
		NativeNetworkID:    types.StringValue(profile.NativeNetworkID),
		TaggedNetworkIDs:   setFromStrings(profile.TaggedNetworkIDs, diagnostics),
		UntaggedNetworkIDs: setFromStrings(profile.UntaggedNetworkIDs, diagnostics),
	}
}
