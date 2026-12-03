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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/Biodiscus/terraform-provider-omada/internal/omada"
)

const (
	openSecurityName       = "open"
	personalSecurityName   = "wpa_personal"
	enterpriseSecurityName = "wpa_enterprise"

	band24GHzName = "2.4ghz"
	band5GHzName  = "5ghz"

	pmfRequiredName = "required"
	pmfOptionalName = "optional"
	pmfDisabledName = "disabled"
)

type ssidAPI interface {
	CreateSSID(ctx context.Context, wlanGroupID string, ssid omada.SSID) (string, error)
	GetSSID(ctx context.Context, wlanGroupID string, id string) (omada.SSID, error)
	UpdateSSID(ctx context.Context, wlanGroupID string, id string, ssid omada.SSID) error
	DeleteSSID(ctx context.Context, wlanGroupID string, id string) error
}

type ssidResource struct {
	api ssidAPI
}

type ssidModel struct {
	ID                types.String    `tfsdk:"id"`
	WLANGroupID       types.String    `tfsdk:"wlan_group_id"`
	Name              types.String    `tfsdk:"name"`
	Bands             types.Set       `tfsdk:"bands"`
	Security          types.String    `tfsdk:"security"`
	Passphrase        types.String    `tfsdk:"passphrase"`
	RadiusProfileID   types.String    `tfsdk:"radius_profile_id"`
	VLANID            types.Int64     `tfsdk:"vlan_id"`
	IsHidden          types.Bool      `tfsdk:"hidden"`
	ProtectedFrames   types.String    `tfsdk:"protected_management_frames"`
	ClientRateLimitID types.String    `tfsdk:"client_rate_limit_id"`
	SSIDRateLimitID   types.String    `tfsdk:"ssid_rate_limit_id"`
	HotspotV2         *hotspotV2Model `tfsdk:"hotspot_v2"`
}

func NewSSIDResource() resource.Resource {
	return &ssidResource{}
}

func (r *ssidResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_ssid"
}

func (r *ssidResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A Wi-Fi network. Not managed: 6 GHz, WPA3, PPSK, MAC filters, schedules, per-AP overrides and the enabled switch. " +
			"Settings that are not listed here keep the value the controller has.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"wlan_group_id": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{Required: true},
			"bands": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "\"" + band24GHzName + "\" and/or \"" + band5GHzName + "\".",
			},
			"security": schema.StringAttribute{
				Required:    true,
				Description: "One of \"" + openSecurityName + "\", \"" + personalSecurityName + "\" (WPA2 with AES) or \"" + enterpriseSecurityName + "\" (WPA2 with AES).",
			},
			"passphrase":        schema.StringAttribute{Optional: true, Sensitive: true, Description: "Required for wpa_personal."},
			"radius_profile_id": schema.StringAttribute{Optional: true, Description: "Required for wpa_enterprise."},
			"vlan_id":           schema.Int64Attribute{Optional: true, Description: "Put the SSID on this VLAN. Leave out for the default network."},
			"hidden":            schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false), Description: "Do not broadcast the name."},
			"protected_management_frames": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "One of \"" + pmfRequiredName + "\", \"" + pmfOptionalName + "\" or \"" + pmfDisabledName + "\". Defaults to required for wpa_enterprise and disabled for wpa_personal. Not used by open networks.",
			},
			"client_rate_limit_id": schema.StringAttribute{Optional: true, Description: "Id of an omada_rate_limit_profile applied to each client."},
			"ssid_rate_limit_id":   schema.StringAttribute{Optional: true, Description: "Id of an omada_rate_limit_profile applied to the whole SSID."},
			"hotspot_v2":           hotspotV2Attribute(),
		},
	}
}

func (r *ssidResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[ssidAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *ssidResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan ssidModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	ssid := ssidFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateSSID(ctx, plan.WLANGroupID.ValueString(), ssid)
	if err != nil {
		response.Diagnostics.AddError("Cannot create SSID", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	plan.ProtectedFrames = pmfNameOrNull(ssid.PMFMode)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *ssidResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state ssidModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	ssid, err := r.api.GetSSID(ctx, state.WLANGroupID.ValueString(), state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read SSID", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromSSID(ssid, state.WLANGroupID, &response.Diagnostics))...)
}

func (r *ssidResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state ssidModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	ssid := ssidFromModel(ctx, plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateSSID(ctx, state.WLANGroupID.ValueString(), state.ID.ValueString(), ssid); err != nil {
		response.Diagnostics.AddError("Cannot update SSID", err.Error())
		return
	}
	plan.ID = state.ID
	plan.ProtectedFrames = pmfNameOrNull(ssid.PMFMode)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *ssidResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state ssidModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteSSID(ctx, state.WLANGroupID.ValueString(), state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete SSID", err.Error())
	}
}

// The id of an SSID is only unique inside its WLAN group, so import takes both: "<wlan_group_id>/<ssid_id>".
func (r *ssidResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	wlanGroupID, ssidID, isValid := splitImportID(request.ID)
	if !isValid {
		response.Diagnostics.AddError("Invalid import id", "Use the format <wlan_group_id>/<ssid_id>.")
		return
	}
	response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("wlan_group_id"), wlanGroupID)...)
	response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("id"), ssidID)...)
}

func ssidFromModel(ctx context.Context, model ssidModel, diagnostics *diag.Diagnostics) omada.SSID {
	ssid := omada.SSID{
		Name:        model.Name.ValueString(),
		Band:        bandFromNames(stringsFromSet(ctx, model.Bands, diagnostics), diagnostics),
		IsBroadcast: !model.IsHidden.ValueBool(),
		VLAN:        vlanSettingsFromID(model.VLANID),
		ClientLimit: omada.RateLimitReference{ProfileID: model.ClientRateLimitID.ValueString()},
		SSIDLimit:   omada.RateLimitReference{ProfileID: model.SSIDRateLimitID.ValueString()},
		HotspotV2:   hotspotV2FromModel(model.HotspotV2),
	}
	applySecurity(&ssid, model, diagnostics)
	return ssid
}

func applySecurity(ssid *omada.SSID, model ssidModel, diagnostics *diag.Diagnostics) {
	switch model.Security.ValueString() {
	case openSecurityName:
		ssid.Security = omada.OpenSecurity
	case personalSecurityName:
		ssid.Security = omada.PersonalSecurity
		ssid.PMFMode = pmfModeOrDefault(model.ProtectedFrames, omada.PMFDisabled, diagnostics)
		ssid.Personal = omada.NewPersonalSettings(model.Passphrase.ValueString())
		if model.Passphrase.IsNull() {
			diagnostics.AddAttributeError(path.Root("passphrase"), "Missing passphrase", "A wpa_personal SSID needs a passphrase.")
		}
	case enterpriseSecurityName:
		ssid.Security = omada.EnterpriseSecurity
		ssid.PMFMode = pmfModeOrDefault(model.ProtectedFrames, omada.PMFRequired, diagnostics)
		ssid.Enterprise = omada.NewEnterpriseSetting(model.RadiusProfileID.ValueString())
		if model.RadiusProfileID.IsNull() {
			diagnostics.AddAttributeError(path.Root("radius_profile_id"), "Missing RADIUS profile", "A wpa_enterprise SSID needs a RADIUS profile.")
		}
	default:
		diagnostics.AddAttributeError(path.Root("security"), "Invalid security",
			fmt.Sprintf("security must be %q, %q or %q, got %q.", openSecurityName, personalSecurityName, enterpriseSecurityName, model.Security.ValueString()))
	}
}

func bandFromNames(names []string, diagnostics *diag.Diagnostics) int64 {
	var band int64
	for _, name := range names {
		switch name {
		case band24GHzName:
			band |= omada.Band24GHz
		case band5GHzName:
			band |= omada.Band5GHz
		default:
			diagnostics.AddAttributeError(path.Root("bands"), "Invalid band", fmt.Sprintf("bands must be %q or %q, got %q.", band24GHzName, band5GHzName, name))
		}
	}
	return band
}

func namesFromBand(band int64, diagnostics *diag.Diagnostics) types.Set {
	var names []string
	if band&omada.Band24GHz != 0 {
		names = append(names, band24GHzName)
	}
	if band&omada.Band5GHz != 0 {
		names = append(names, band5GHzName)
	}
	if band&^(omada.Band24GHz|omada.Band5GHz) != 0 {
		diagnostics.AddError("Unsupported band", fmt.Sprintf("The SSID uses band value %d, which includes bands this provider does not manage.", band))
	}
	return setFromStrings(names, diagnostics)
}

func vlanSettingsFromID(vlanID types.Int64) omada.VLANSettings {
	if vlanID.IsNull() {
		return omada.VLANSettings{Mode: omada.DefaultVLANMode}
	}
	return omada.VLANSettings{
		Mode:         omada.CustomVLANMode,
		CustomConfig: &omada.CustomVLANConfig{Source: omada.VLANIDSource, VLANID: vlanID.ValueInt64()},
	}
}

func vlanIDFromSettings(settings omada.VLANSettings) types.Int64 {
	isCustomVLANID := settings.Mode == omada.CustomVLANMode && settings.CustomConfig != nil && settings.CustomConfig.Source == omada.VLANIDSource
	if !isCustomVLANID {
		return types.Int64Null()
	}
	return types.Int64Value(settings.CustomConfig.VLANID)
}

func pmfModeOrDefault(configured types.String, defaultMode int64, diagnostics *diag.Diagnostics) int64 {
	if configured.IsNull() || configured.IsUnknown() {
		return defaultMode
	}
	switch configured.ValueString() {
	case pmfRequiredName:
		return omada.PMFRequired
	case pmfOptionalName:
		return omada.PMFOptional
	case pmfDisabledName:
		return omada.PMFDisabled
	}
	diagnostics.AddAttributeError(path.Root("protected_management_frames"), "Invalid value",
		fmt.Sprintf("must be %q, %q or %q, got %q.", pmfRequiredName, pmfOptionalName, pmfDisabledName, configured.ValueString()))
	return defaultMode
}

func pmfNameOrNull(mode int64) types.String {
	switch mode {
	case omada.PMFRequired:
		return types.StringValue(pmfRequiredName)
	case omada.PMFOptional:
		return types.StringValue(pmfOptionalName)
	case omada.PMFDisabled:
		return types.StringValue(pmfDisabledName)
	}
	return types.StringNull()
}

func modelFromSSID(ssid omada.SSID, wlanGroupID types.String, diagnostics *diag.Diagnostics) ssidModel {
	model := ssidModel{
		ID:                types.StringValue(ssid.ID),
		WLANGroupID:       wlanGroupID,
		Name:              types.StringValue(ssid.Name),
		Bands:             namesFromBand(ssid.Band, diagnostics),
		Security:          types.StringValue(securityName(ssid.Security, diagnostics)),
		Passphrase:        types.StringNull(),
		RadiusProfileID:   types.StringNull(),
		VLANID:            vlanIDFromSettings(ssid.VLAN),
		IsHidden:          types.BoolValue(!ssid.IsBroadcast),
		ProtectedFrames:   pmfNameOrNull(ssid.PMFMode),
		ClientRateLimitID: stringOrNull(ssid.ClientLimit.ProfileID),
		SSIDRateLimitID:   stringOrNull(ssid.SSIDLimit.ProfileID),
		HotspotV2:         hotspotV2ModelFromSettings(ssid.HotspotV2),
	}
	if ssid.Personal != nil {
		model.Passphrase = types.StringValue(ssid.Personal.Passphrase)
	}
	if ssid.Enterprise != nil {
		model.RadiusProfileID = types.StringValue(ssid.Enterprise.RadiusProfileID)
	}
	return model
}

func securityName(security int64, diagnostics *diag.Diagnostics) string {
	switch security {
	case omada.OpenSecurity:
		return openSecurityName
	case omada.PersonalSecurity:
		return personalSecurityName
	case omada.EnterpriseSecurity:
		return enterpriseSecurityName
	}
	diagnostics.AddError("Unsupported security", fmt.Sprintf("The SSID uses security type %d, which this provider does not manage.", security))
	return ""
}
