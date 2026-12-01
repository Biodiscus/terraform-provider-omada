package provider

import (
	"context"
	"fmt"
	"net/netip"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

type ipGroupAPI interface {
	CreateIPGroup(ctx context.Context, group omada.IPGroup) (string, error)
	GetIPGroup(ctx context.Context, id string) (omada.IPGroup, error)
	UpdateIPGroup(ctx context.Context, id string, group omada.IPGroup) error
	DeleteIPGroup(ctx context.Context, groupType int64, id string) error
}

type ipGroupResource struct {
	api ipGroupAPI
}

type ipGroupModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	IPAddresses types.Set    `tfsdk:"ip_addresses"`
	Ports       types.Set    `tfsdk:"ports"`
}

func NewIPGroupResource() resource.Resource {
	return &ipGroupResource{}
}

func (r *ipGroupResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_ip_group"
}

func (r *ipGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A group of IPv4 addresses, optionally with ports, for use in firewall rules.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true},
			"ip_addresses": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "Addresses or networks in CIDR notation, for example 192.168.2.22/32.",
			},
			"ports": schema.SetAttribute{
				Optional:      true,
				ElementType:   types.StringType,
				Description:   "Ports or port ranges, for example 53 or 8000-8100. Leave out for a group of addresses only. Adding or removing all ports replaces the group.",
				PlanModifiers: []planmodifier.Set{setplanmodifier.RequiresReplaceIf(portsAppearOrDisappear, "", "")},
			},
		},
	}
}

func portsAppearOrDisappear(_ context.Context, request planmodifier.SetRequest, response *setplanmodifier.RequiresReplaceIfFuncResponse) {
	response.RequiresReplace = request.StateValue.IsNull() != request.PlanValue.IsNull()
}

func (r *ipGroupResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[ipGroupAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *ipGroupResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan ipGroupModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	group := ipGroupFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateIPGroup(ctx, group)
	if err != nil {
		response.Diagnostics.AddError("Cannot create IP group", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *ipGroupResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state ipGroupModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	group, err := r.api.GetIPGroup(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read IP group", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromIPGroup(group, &response.Diagnostics))...)
}

func (r *ipGroupResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state ipGroupModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	group := ipGroupFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateIPGroup(ctx, state.ID.ValueString(), group); err != nil {
		response.Diagnostics.AddError("Cannot update IP group", err.Error())
		return
	}
	plan.ID = state.ID
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *ipGroupResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state ipGroupModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteIPGroup(ctx, groupTypeOf(state), state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete IP group", err.Error())
	}
}

func (r *ipGroupResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

func groupTypeOf(model ipGroupModel) int64 {
	if model.Ports.IsNull() {
		return omada.IPGroupType
	}
	return omada.IPPortGroupType
}

func ipGroupFromModel(ctx context.Context, model ipGroupModel, diagnostics *diag.Diagnostics) omada.IPGroup {
	group := omada.IPGroup{Name: model.Name.ValueString(), Type: groupTypeOf(model)}
	for _, cidr := range stringsFromSet(ctx, model.IPAddresses, diagnostics) {
		prefix, err := netip.ParsePrefix(cidr)
		if err != nil || !prefix.Addr().Is4() {
			diagnostics.AddAttributeError(path.Root("ip_addresses"), "Invalid IPv4 address",
				fmt.Sprintf("%q is not an IPv4 address in CIDR notation, for example 192.168.2.22/32.", cidr))
			continue
		}
		group.IPList = append(group.IPList, omada.IPRange{IP: prefix.Addr().String(), Mask: int64(prefix.Bits())})
	}
	if !model.Ports.IsNull() {
		group.PortList = stringsFromSet(ctx, model.Ports, diagnostics)
	}
	return group
}

func modelFromIPGroup(group omada.IPGroup, diagnostics *diag.Diagnostics) ipGroupModel {
	var addresses []string
	for _, entry := range group.IPList {
		addresses = append(addresses, fmt.Sprintf("%s/%d", entry.IP, entry.Mask))
	}
	model := ipGroupModel{
		ID:          types.StringValue(group.ID),
		Name:        types.StringValue(group.Name),
		IPAddresses: setFromStrings(addresses, diagnostics),
		Ports:       types.SetNull(types.StringType),
	}
	if len(group.PortList) > 0 {
		model.Ports = setFromStrings(group.PortList, diagnostics)
	}
	return model
}
