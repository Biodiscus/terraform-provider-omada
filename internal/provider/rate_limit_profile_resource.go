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

type rateLimitProfileAPI interface {
	CreateRateLimitProfile(ctx context.Context, profile omada.RateLimitProfile) (string, error)
	GetRateLimitProfile(ctx context.Context, id string) (omada.RateLimitProfile, error)
	UpdateRateLimitProfile(ctx context.Context, id string, profile omada.RateLimitProfile) error
	DeleteRateLimitProfile(ctx context.Context, id string) error
}

type rateLimitProfileResource struct {
	api rateLimitProfileAPI
}

type rateLimitProfileModel struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	DownloadKbps types.Int64  `tfsdk:"download_limit_kbps"`
	UploadKbps   types.Int64  `tfsdk:"upload_limit_kbps"`
}

func NewRateLimitProfileResource() resource.Resource {
	return &rateLimitProfileResource{}
}

func (r *rateLimitProfileResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_rate_limit_profile"
}

func (r *rateLimitProfileResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A bandwidth limit that SSIDs and clients can use.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true},
			"download_limit_kbps": schema.Int64Attribute{
				Optional: true, Description: "1 to 10485760 kilobits per second. Leave out for no download limit.",
			},
			"upload_limit_kbps": schema.Int64Attribute{
				Optional: true, Description: "1 to 10485760 kilobits per second. Leave out for no upload limit.",
			},
		},
	}
}

func (r *rateLimitProfileResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[rateLimitProfileAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *rateLimitProfileResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan rateLimitProfileModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateRateLimitProfile(ctx, rateLimitFromModel(plan))
	if err != nil {
		response.Diagnostics.AddError("Cannot create rate limit profile", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *rateLimitProfileResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state rateLimitProfileModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	profile, err := r.api.GetRateLimitProfile(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read rate limit profile", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromRateLimit(profile))...)
}

func (r *rateLimitProfileResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state rateLimitProfileModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateRateLimitProfile(ctx, state.ID.ValueString(), rateLimitFromModel(plan)); err != nil {
		response.Diagnostics.AddError("Cannot update rate limit profile", err.Error())
		return
	}
	plan.ID = state.ID
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *rateLimitProfileResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state rateLimitProfileModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteRateLimitProfile(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete rate limit profile", err.Error())
	}
}

func (r *rateLimitProfileResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

func rateLimitFromModel(model rateLimitProfileModel) omada.RateLimitProfile {
	return omada.RateLimitProfile{
		Name:             model.Name.ValueString(),
		DownLimitEnabled: !model.DownloadKbps.IsNull(),
		DownLimit:        model.DownloadKbps.ValueInt64(),
		UpLimitEnabled:   !model.UploadKbps.IsNull(),
		UpLimit:          model.UploadKbps.ValueInt64(),
	}
}

func modelFromRateLimit(profile omada.RateLimitProfile) rateLimitProfileModel {
	return rateLimitProfileModel{
		ID:           types.StringValue(profile.ID),
		Name:         types.StringValue(profile.Name),
		DownloadKbps: limitOrNull(profile.DownLimitEnabled, profile.DownLimit),
		UploadKbps:   limitOrNull(profile.UpLimitEnabled, profile.UpLimit),
	}
}

func limitOrNull(isEnabled bool, kbps int64) types.Int64 {
	if !isEnabled {
		return types.Int64Null()
	}
	return types.Int64Value(kbps)
}
