package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

func TestFirewallACLSurvivesAModelRoundTrip(t *testing.T) {
	var diagnostics diag.Diagnostics
	original := omada.FirewallACL{
		ID: "a1", Name: "Deny IOT", Enabled: true, Index: 2, Policy: 0, Protocols: []int64{256},
		SourceType: omada.NetworkEndpointType, SourceIDs: []string{"n1"},
		DestinationType: omada.IPGroupEndpointType, DestinationIDs: []string{"g1"},
	}

	result := aclFromModel(t.Context(), modelFromACL(original, &diagnostics), &diagnostics)

	if diagnostics.HasError() {
		t.Fatalf("diagnostics: %v", diagnostics)
	}
	if result.Policy != 0 || result.SourceType != omada.NetworkEndpointType || result.DestinationType != omada.IPGroupEndpointType ||
		result.Protocols[0] != 256 || result.DestinationIDs[0] != "g1" {
		t.Errorf("result = %+v, want the original rule", result)
	}
}

func TestFirewallACLNeverSendsItsPosition(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := modelFromACL(omada.FirewallACL{Name: "rule", Index: 4}, &diagnostics)

	acl := aclFromModel(t.Context(), model, &diagnostics)

	if acl.Index != 0 {
		t.Errorf("index = %d, want 0 so that the position is left to the controller", acl.Index)
	}
}

func TestPolicyNameMapsToTheControllerNumber(t *testing.T) {
	var diagnostics diag.Diagnostics

	allow := policyNumber(allowPolicyName, &diagnostics)
	deny := policyNumber(denyPolicyName, &diagnostics)

	if allow != 1 || deny != 0 || diagnostics.HasError() {
		t.Errorf("allow = %d, deny = %d, diagnostics = %v", allow, deny, diagnostics)
	}
}

func TestUnknownPolicyIsRejected(t *testing.T) {
	var diagnostics diag.Diagnostics

	policyNumber("drop", &diagnostics)

	if !diagnostics.HasError() {
		t.Error("want an error for an unknown policy")
	}
}
