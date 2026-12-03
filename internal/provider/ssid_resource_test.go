package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/Biodiscus/terraform-provider-omada/internal/omada"
)

func personalSSIDModel(t *testing.T) ssidModel {
	t.Helper()
	var diagnostics diag.Diagnostics
	return ssidModel{
		WLANGroupID:       types.StringValue("g1"),
		Name:              types.StringValue("home"),
		Bands:             setFromStrings([]string{band24GHzName, band5GHzName}, &diagnostics),
		Security:          types.StringValue(personalSecurityName),
		Passphrase:        types.StringValue("correct horse"),
		RadiusProfileID:   types.StringNull(),
		VLANID:            types.Int64Null(),
		IsHidden:          types.BoolValue(false),
		ProtectedFrames:   types.StringNull(),
		ClientRateLimitID: types.StringNull(),
		SSIDRateLimitID:   types.StringNull(),
	}
}

func TestSSIDWithBothBandsUsesTheCombinedBandValue(t *testing.T) {
	var diagnostics diag.Diagnostics

	ssid := ssidFromModel(t.Context(), personalSSIDModel(t), &diagnostics)

	if ssid.Band != omada.Band24GHz|omada.Band5GHz || diagnostics.HasError() {
		t.Errorf("band = %d, diagnostics = %v, want 3", ssid.Band, diagnostics)
	}
}

func TestPersonalSSIDDefaultsToDisabledProtectedFrames(t *testing.T) {
	var diagnostics diag.Diagnostics

	ssid := ssidFromModel(t.Context(), personalSSIDModel(t), &diagnostics)

	if ssid.PMFMode != omada.PMFDisabled || ssid.Personal == nil || ssid.Personal.Passphrase != "correct horse" {
		t.Errorf("ssid = %+v, want disabled PMF and the passphrase", ssid)
	}
}

func TestEnterpriseSSIDRequiresProtectedFramesAndARadiusProfile(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := personalSSIDModel(t)
	model.Security = types.StringValue(enterpriseSecurityName)
	model.RadiusProfileID = types.StringValue("r1")

	ssid := ssidFromModel(t.Context(), model, &diagnostics)

	if ssid.PMFMode != omada.PMFRequired || ssid.Enterprise == nil || ssid.Enterprise.RadiusProfileID != "r1" || ssid.Personal != nil {
		t.Errorf("ssid = %+v, want required PMF and RADIUS profile r1", ssid)
	}
}

func TestPersonalSSIDWithoutPassphraseIsRejected(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := personalSSIDModel(t)
	model.Passphrase = types.StringNull()

	ssidFromModel(t.Context(), model, &diagnostics)

	if !diagnostics.HasError() {
		t.Error("want an error for a wpa_personal SSID without a passphrase")
	}
}

func TestSSIDOnAVLANSurvivesAModelRoundTrip(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := personalSSIDModel(t)
	model.VLANID = types.Int64Value(420)
	model.IsHidden = types.BoolValue(true)

	result := modelFromSSID(ssidFromModel(t.Context(), model, &diagnostics), model.WLANGroupID, &diagnostics)

	if result.VLANID.ValueInt64() != 420 || !result.IsHidden.ValueBool() || diagnostics.HasError() {
		t.Errorf("result = %+v, diagnostics = %v, want VLAN 420 and hidden", result, diagnostics)
	}
}

func TestSSIDWithoutVLANUsesTheDefaultNetwork(t *testing.T) {
	var diagnostics diag.Diagnostics

	ssid := ssidFromModel(t.Context(), personalSSIDModel(t), &diagnostics)

	if ssid.VLAN.Mode != omada.DefaultVLANMode {
		t.Errorf("vlan mode = %d, want the default network", ssid.VLAN.Mode)
	}
}

func TestSSIDOnAnUnsupportedBandIsReported(t *testing.T) {
	var diagnostics diag.Diagnostics

	namesFromBand(4, &diagnostics)

	if !diagnostics.HasError() {
		t.Error("want an error for a band this provider does not manage")
	}
}

func TestImportIDNeedsAWLANGroupAndAnSSID(t *testing.T) {
	group, ssid, isValid := splitImportID("g1/s1")
	_, _, isMissingSSIDValid := splitImportID("g1")

	if group != "g1" || ssid != "s1" || !isValid || isMissingSSIDValid {
		t.Errorf("group = %q, ssid = %q, valid = %v, missing valid = %v", group, ssid, isValid, isMissingSSIDValid)
	}
}

func passpointModel() *hotspotV2Model {
	return &hotspotV2Model{
		OperatorDomain:       "example.org",
		OperatorFriendlyName: "Example",
		HasInternet:          true,
		AvailabilityIPv4:     3,
		Realms: []hotspotRealmModel{{
			Name:       "example.org",
			EAPMethods: []eapMethodModel{{Method: 21, Parameters: []eapParameterModel{{ID: 2, Value: 1}}}},
		}},
	}
}

func TestSSIDWithHotspotV2SurvivesAModelRoundTrip(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := personalSSIDModel(t)
	model.HotspotV2 = passpointModel()

	ssid := ssidFromModel(t.Context(), model, &diagnostics)
	result := modelFromSSID(ssid, model.WLANGroupID, &diagnostics)

	if !ssid.HotspotV2.IsEnabled || !reflect.DeepEqual(result.HotspotV2, model.HotspotV2) {
		t.Errorf("hotspot = %+v, want %+v enabled", result.HotspotV2, model.HotspotV2)
	}
}

func TestSSIDWithoutHotspotV2SendsNoSettings(t *testing.T) {
	var diagnostics diag.Diagnostics

	ssid := ssidFromModel(t.Context(), personalSSIDModel(t), &diagnostics)

	if ssid.HotspotV2 != nil {
		t.Errorf("hotspot = %+v, want none", ssid.HotspotV2)
	}
}

func TestSSIDWithHotspotV2SwitchedOffIsReadWithoutTheBlock(t *testing.T) {
	var diagnostics diag.Diagnostics
	ssid := ssidFromModel(t.Context(), personalSSIDModel(t), &diagnostics)
	ssid.HotspotV2 = &omada.HotspotV2Settings{IsEnabled: false, OperatorDomain: "example.org"}

	result := modelFromSSID(ssid, types.StringValue("g1"), &diagnostics)

	if result.HotspotV2 != nil {
		t.Errorf("hotspot = %+v, want none while the controller has it switched off", result.HotspotV2)
	}
}

func TestSSIDModelWithHotspotV2FitsTheSchema(t *testing.T) {
	var schemaResponse resource.SchemaResponse
	NewSSIDResource().Schema(t.Context(), resource.SchemaRequest{}, &schemaResponse)
	model := personalSSIDModel(t)
	model.HotspotV2 = passpointModel()
	state := tfsdk.State{Schema: schemaResponse.Schema}

	diagnostics := state.Set(t.Context(), model)

	if diagnostics.HasError() || schemaResponse.Diagnostics.HasError() {
		t.Errorf("diagnostics = %v, want the model to fit the schema", diagnostics)
	}
}
