package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

const (
	clockLayout    = "15:04"
	minutesPerHour = 60
)

var dayNames = [...]string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

var periodAttributeTypes = map[string]attr.Type{"day": types.StringType, "start": types.StringType, "end": types.StringType}

type timeRangeAPI interface {
	CreateTimeRange(ctx context.Context, timeRange omada.TimeRange) (string, error)
	GetTimeRange(ctx context.Context, id string) (omada.TimeRange, error)
	UpdateTimeRange(ctx context.Context, id string, timeRange omada.TimeRange) error
	DeleteTimeRange(ctx context.Context, id string) error
}

type timeRangeResource struct {
	api timeRangeAPI
}

type timeRangeModel struct {
	ID      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Periods types.Set    `tfsdk:"periods"`
}

type periodModel struct {
	Day   types.String `tfsdk:"day"`
	Start types.String `tfsdk:"start"`
	End   types.String `tfsdk:"end"`
}

func NewTimeRangeResource() resource.Resource {
	return &timeRangeResource{}
}

func (r *timeRangeResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_time_range"
}

func (r *timeRangeResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A weekly schedule. The provider always stores it with one entry per day. A range that the controller " +
			"stores as every day, weekdays or weekend is read as the matching days.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true},
			"periods": schema.SetNestedAttribute{
				Required:    true,
				Description: "When the range is active. At most 7 periods, and periods on the same day must not overlap.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"day":   schema.StringAttribute{Required: true, Description: "monday, tuesday, wednesday, thursday, friday, saturday or sunday."},
						"start": schema.StringAttribute{Required: true, Description: "Time of day as HH:MM, for example 08:00."},
						"end":   schema.StringAttribute{Required: true, Description: "Time of day as HH:MM, after start."},
					},
				},
			},
		},
	}
}

func (r *timeRangeResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[timeRangeAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *timeRangeResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan timeRangeModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	timeRange := timeRangeFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateTimeRange(ctx, timeRange)
	if err != nil {
		response.Diagnostics.AddError("Cannot create time range", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *timeRangeResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state timeRangeModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	timeRange, err := r.api.GetTimeRange(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read time range", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromTimeRange(timeRange, &response.Diagnostics))...)
}

func (r *timeRangeResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state timeRangeModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	timeRange := timeRangeFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateTimeRange(ctx, state.ID.ValueString(), timeRange); err != nil {
		response.Diagnostics.AddError("Cannot update time range", err.Error())
		return
	}
	plan.ID = state.ID
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *timeRangeResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state timeRangeModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteTimeRange(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete time range", err.Error())
	}
}

func (r *timeRangeResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

func timeRangeFromModel(ctx context.Context, model timeRangeModel, diagnostics *diag.Diagnostics) omada.TimeRange {
	var periods []periodModel
	diagnostics.Append(model.Periods.ElementsAs(ctx, &periods, false)...)

	timeRange := omada.TimeRange{Name: model.Name.ValueString()}
	for _, period := range periods {
		timeRange.Periods = append(timeRange.Periods, periodFromModel(period, diagnostics))
	}
	return timeRange
}

func periodFromModel(period periodModel, diagnostics *diag.Diagnostics) omada.TimePeriod {
	startMinute := minuteOfDay(period.Start.ValueString(), diagnostics)
	endMinute := minuteOfDay(period.End.ValueString(), diagnostics)
	if endMinute <= startMinute {
		diagnostics.AddAttributeError(path.Root("periods"), "Invalid period",
			fmt.Sprintf("%s starts at %s and must end after that, not at %s.", period.Day.ValueString(), period.Start.ValueString(), period.End.ValueString()))
	}
	return omada.TimePeriod{Day: dayNumber(period.Day.ValueString(), diagnostics), StartMinute: startMinute, EndMinute: endMinute}
}

func dayNumber(name string, diagnostics *diag.Diagnostics) int64 {
	for index, dayName := range dayNames {
		if dayName == name {
			return int64(index + 1)
		}
	}
	diagnostics.AddAttributeError(path.Root("periods"), "Invalid day", fmt.Sprintf("day must be one of %v, got %q.", dayNames, name))
	return 1
}

// minuteOfDay is strict about the format, so a value that is stored as 08:00 never reads back as 8:00.
func minuteOfDay(clock string, diagnostics *diag.Diagnostics) int64 {
	parsed, err := time.Parse(clockLayout, clock)
	if err != nil || parsed.Format(clockLayout) != clock {
		diagnostics.AddAttributeError(path.Root("periods"), "Invalid time", fmt.Sprintf("%q is not a time of day as HH:MM, for example 08:00.", clock))
		return 0
	}
	return int64(parsed.Hour()*minutesPerHour + parsed.Minute())
}

func modelFromTimeRange(timeRange omada.TimeRange, diagnostics *diag.Diagnostics) timeRangeModel {
	var periods []attr.Value
	for _, period := range timeRange.Periods {
		periods = append(periods, types.ObjectValueMust(periodAttributeTypes, map[string]attr.Value{
			"day":   types.StringValue(dayNames[period.Day-1]),
			"start": types.StringValue(clockOfMinute(period.StartMinute)),
			"end":   types.StringValue(clockOfMinute(period.EndMinute)),
		}))
	}
	periodSet, setDiagnostics := types.SetValue(types.ObjectType{AttrTypes: periodAttributeTypes}, periods)
	diagnostics.Append(setDiagnostics...)

	return timeRangeModel{ID: types.StringValue(timeRange.ID), Name: types.StringValue(timeRange.Name), Periods: periodSet}
}

func clockOfMinute(minute int64) string {
	return fmt.Sprintf("%02d:%02d", minute/minutesPerHour, minute%minutesPerHour)
}
