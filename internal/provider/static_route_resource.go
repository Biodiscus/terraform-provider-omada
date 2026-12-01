package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

type staticRouteAPI interface {
	CreateStaticRoute(ctx context.Context, route omada.StaticRoute) (string, error)
	GetStaticRoute(ctx context.Context, id string) (omada.StaticRoute, error)
	UpdateStaticRoute(ctx context.Context, id string, route omada.StaticRoute) error
	DeleteStaticRoute(ctx context.Context, id string) error
}

type staticRouteResource struct {
	api staticRouteAPI
}

type staticRouteModel struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Enabled      types.Bool   `tfsdk:"enabled"`
	Destinations types.Set    `tfsdk:"destinations"`
	NextHop      types.String `tfsdk:"next_hop"`
	Metric       types.Int64  `tfsdk:"metric"`
}

func NewStaticRouteResource() resource.Resource {
	return &staticRouteResource{}
}

func (r *staticRouteResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_static_route"
}

func (r *staticRouteResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A static route through a next hop address. Route names are unique per site.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":    schema.StringAttribute{Required: true},
			"enabled": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"destinations": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "Destination networks in CIDR notation, for example 10.9.0.0/24.",
			},
			"next_hop": schema.StringAttribute{Required: true, Description: "IP address of the next hop."},
			"metric": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(0), Description: "0 to 15.",
			},
		},
	}
}

func (r *staticRouteResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[staticRouteAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *staticRouteResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan staticRouteModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateStaticRoute(ctx, routeFromModel(ctx, plan, &response.Diagnostics))
	if err != nil {
		response.Diagnostics.AddError("Cannot create static route", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *staticRouteResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state staticRouteModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	route, err := r.api.GetStaticRoute(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read static route", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromRoute(route, &response.Diagnostics))...)
}

func (r *staticRouteResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state staticRouteModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateStaticRoute(ctx, state.ID.ValueString(), routeFromModel(ctx, plan, &response.Diagnostics)); err != nil {
		response.Diagnostics.AddError("Cannot update static route", err.Error())
		return
	}
	plan.ID = state.ID
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *staticRouteResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state staticRouteModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteStaticRoute(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete static route", err.Error())
	}
}

func (r *staticRouteResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

func routeFromModel(ctx context.Context, model staticRouteModel, diagnostics *diag.Diagnostics) omada.StaticRoute {
	return omada.StaticRoute{
		Name:         model.Name.ValueString(),
		Enabled:      model.Enabled.ValueBool(),
		Destinations: stringsFromSet(ctx, model.Destinations, diagnostics),
		NextHop:      model.NextHop.ValueString(),
		Metric:       model.Metric.ValueInt64(),
	}
}

func modelFromRoute(route omada.StaticRoute, diagnostics *diag.Diagnostics) staticRouteModel {
	return staticRouteModel{
		ID:           types.StringValue(route.ID),
		Name:         types.StringValue(route.Name),
		Enabled:      types.BoolValue(route.Enabled),
		Destinations: setFromStrings(route.Destinations, diagnostics),
		NextHop:      types.StringValue(route.NextHop),
		Metric:       types.Int64Value(route.Metric),
	}
}
