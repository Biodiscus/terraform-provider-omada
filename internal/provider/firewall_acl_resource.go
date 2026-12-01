package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

const (
	allowPolicyName = "allow"
	denyPolicyName  = "deny"
	allProtocols    = 256

	networkEndpointName = "network"
	ipGroupEndpointName = "ip_group"
)

type firewallACLAPI interface {
	CreateFirewallACL(ctx context.Context, acl omada.FirewallACL) (string, error)
	GetFirewallACL(ctx context.Context, aclType int64, id string) (omada.FirewallACL, error)
	UpdateFirewallACL(ctx context.Context, id string, acl omada.FirewallACL) error
	DeleteFirewallACL(ctx context.Context, id string) error
}

type firewallACLResource struct {
	api         firewallACLAPI
	aclType     int64
	nameSuffix  string
	description string
}

type firewallACLModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	Policy          types.String `tfsdk:"policy"`
	Protocols       types.Set    `tfsdk:"protocols"`
	SourceType      types.String `tfsdk:"source_type"`
	SourceIDs       types.Set    `tfsdk:"source_ids"`
	DestinationType types.String `tfsdk:"destination_type"`
	DestinationIDs  types.Set    `tfsdk:"destination_ids"`
	Position        types.Int64  `tfsdk:"position"`
}

func NewFirewallACLResource() resource.Resource {
	return &firewallACLResource{
		aclType:    omada.GatewayACLType,
		nameSuffix: "_firewall_acl",
		description: "A gateway firewall rule for traffic from the LAN to the WAN. The controller evaluates rules in order, " +
			"and a new rule goes to the end of the list. Chain rules with depends_on to get a fixed order. " +
			"The controller only accepts \"ip_group\" as destination_type for these rules.",
	}
}

func NewSwitchACLResource() resource.Resource {
	return &firewallACLResource{
		aclType:    omada.SwitchACLType,
		nameSuffix: "_switch_acl",
		description: "A switch ACL rule. The controller evaluates rules in order, and a new rule goes to the end of the list. " +
			"Chain rules with depends_on to get a fixed order.",
	}
}

func (r *firewallACLResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + r.nameSuffix
}

func (r *firewallACLResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	endpointTypes := "\"" + networkEndpointName + "\" or \"" + ipGroupEndpointName + "\""
	response.Schema = schema.Schema{
		Description: r.description,
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name":    schema.StringAttribute{Required: true, Description: "Unique within the site."},
			"enabled": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
			"policy":  schema.StringAttribute{Required: true, Description: "Either \"allow\" or \"deny\"."},
			"protocols": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.Int64Type,
				Default:     setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(allProtocols)})),
				Description: "IP protocol numbers. 256 means all protocols.",
			},
			"source_type":      schema.StringAttribute{Required: true, Description: "Either " + endpointTypes + "."},
			"source_ids":       schema.SetAttribute{Required: true, ElementType: types.StringType},
			"destination_type": schema.StringAttribute{Required: true, Description: "Either " + endpointTypes + "."},
			"destination_ids":  schema.SetAttribute{Required: true, ElementType: types.StringType},
			"position":         schema.Int64Attribute{Computed: true, Description: "Place of the rule in the evaluation order, starting at 1."},
		},
	}
}

func (r *firewallACLResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[firewallACLAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *firewallACLResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan firewallACLModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	acl := aclFromModel(ctx, plan, &response.Diagnostics)
	acl.Type = r.aclType
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateFirewallACL(ctx, acl)
	if err != nil {
		response.Diagnostics.AddError("Cannot create firewall rule", err.Error())
		return
	}
	r.saveACL(ctx, id, &response.State, &response.Diagnostics)
}

func (r *firewallACLResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state firewallACLModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	acl, err := r.api.GetFirewallACL(ctx, r.aclType, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read firewall rule", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromACL(acl, &response.Diagnostics))...)
}

func (r *firewallACLResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state firewallACLModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	acl := aclFromModel(ctx, plan, &response.Diagnostics)
	acl.Type = r.aclType
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateFirewallACL(ctx, state.ID.ValueString(), acl); err != nil {
		response.Diagnostics.AddError("Cannot update firewall rule", err.Error())
		return
	}
	r.saveACL(ctx, state.ID.ValueString(), &response.State, &response.Diagnostics)
}

func (r *firewallACLResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state firewallACLModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteFirewallACL(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete firewall rule", err.Error())
	}
}

func (r *firewallACLResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

// saveACL stores what the controller reports, so the position it assigned becomes known.
func (r *firewallACLResource) saveACL(ctx context.Context, id string, state resourceState, diagnostics *diag.Diagnostics) {
	acl, err := r.api.GetFirewallACL(ctx, r.aclType, id)
	if err != nil {
		diagnostics.AddError("Cannot read firewall rule after saving it", err.Error())
		return
	}
	diagnostics.Append(state.Set(ctx, modelFromACL(acl, diagnostics))...)
}

func aclFromModel(ctx context.Context, model firewallACLModel, diagnostics *diag.Diagnostics) omada.FirewallACL {
	var protocols []int64
	diagnostics.Append(model.Protocols.ElementsAs(ctx, &protocols, false)...)

	acl := omada.FirewallACL{
		Name:           model.Name.ValueString(),
		Enabled:        model.Enabled.ValueBool(),
		Protocols:      protocols,
		SourceIDs:      stringsFromSet(ctx, model.SourceIDs, diagnostics),
		DestinationIDs: stringsFromSet(ctx, model.DestinationIDs, diagnostics),
	}
	acl.Policy = policyNumber(model.Policy.ValueString(), diagnostics)
	acl.SourceType = endpointTypeNumber(model.SourceType.ValueString(), path.Root("source_type"), diagnostics)
	acl.DestinationType = endpointTypeNumber(model.DestinationType.ValueString(), path.Root("destination_type"), diagnostics)
	return acl
}

func policyNumber(name string, diagnostics *diag.Diagnostics) int64 {
	switch name {
	case allowPolicyName:
		return 1
	case denyPolicyName:
		return 0
	}
	diagnostics.AddAttributeError(path.Root("policy"), "Invalid policy", fmt.Sprintf("policy must be %q or %q, got %q.", allowPolicyName, denyPolicyName, name))
	return 0
}

func endpointTypeNumber(name string, attribute path.Path, diagnostics *diag.Diagnostics) int64 {
	switch name {
	case networkEndpointName:
		return omada.NetworkEndpointType
	case ipGroupEndpointName:
		return omada.IPGroupEndpointType
	}
	diagnostics.AddAttributeError(attribute, "Invalid type", fmt.Sprintf("must be %q or %q, got %q.", networkEndpointName, ipGroupEndpointName, name))
	return 0
}

func modelFromACL(acl omada.FirewallACL, diagnostics *diag.Diagnostics) firewallACLModel {
	protocols, protocolDiagnostics := types.SetValueFrom(context.Background(), types.Int64Type, acl.Protocols)
	diagnostics.Append(protocolDiagnostics...)

	return firewallACLModel{
		ID:              types.StringValue(acl.ID),
		Name:            types.StringValue(acl.Name),
		Enabled:         types.BoolValue(acl.Enabled),
		Policy:          types.StringValue(policyName(acl.Policy)),
		Protocols:       protocols,
		SourceType:      types.StringValue(endpointTypeName(acl.SourceType)),
		SourceIDs:       setFromStrings(acl.SourceIDs, diagnostics),
		DestinationType: types.StringValue(endpointTypeName(acl.DestinationType)),
		DestinationIDs:  setFromStrings(acl.DestinationIDs, diagnostics),
		Position:        types.Int64Value(acl.Index),
	}
}

func policyName(number int64) string {
	if number == 1 {
		return allowPolicyName
	}
	return denyPolicyName
}

func endpointTypeName(number int64) string {
	if number == omada.IPGroupEndpointType {
		return ipGroupEndpointName
	}
	return networkEndpointName
}
