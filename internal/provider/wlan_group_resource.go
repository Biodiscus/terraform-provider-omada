package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

type wlanGroupAPI interface {
	CreateWLANGroup(ctx context.Context, group omada.WLANGroup) (string, error)
	GetWLANGroup(ctx context.Context, id string) (omada.WLANGroup, error)
	UpdateWLANGroup(ctx context.Context, id string, group omada.WLANGroup) error
	DeleteWLANGroup(ctx context.Context, id string) error
}

type wlanGroupResource struct {
	api wlanGroupAPI
}

type wlanGroupModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func NewWLANGroupResource() resource.Resource {
	return &wlanGroupResource{}
}

func (r *wlanGroupResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_wlan_group"
}

func (r *wlanGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A group of SSIDs that is assigned to access points. The Default group cannot be deleted.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true},
		},
	}
}

func (r *wlanGroupResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[wlanGroupAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *wlanGroupResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan wlanGroupModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateWLANGroup(ctx, omada.WLANGroup{Name: plan.Name.ValueString()})
	if err != nil {
		response.Diagnostics.AddError("Cannot create WLAN group", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *wlanGroupResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state wlanGroupModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	group, err := r.api.GetWLANGroup(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read WLAN group", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, wlanGroupModel{ID: types.StringValue(group.ID), Name: types.StringValue(group.Name)})...)
}

func (r *wlanGroupResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state wlanGroupModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateWLANGroup(ctx, state.ID.ValueString(), omada.WLANGroup{Name: plan.Name.ValueString()}); err != nil {
		response.Diagnostics.AddError("Cannot update WLAN group", err.Error())
		return
	}
	plan.ID = state.ID
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *wlanGroupResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state wlanGroupModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteWLANGroup(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete WLAN group", err.Error())
	}
}

func (r *wlanGroupResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}
