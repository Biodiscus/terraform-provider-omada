package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

func TestDHCPSettingsWithoutDNSServersUseAutomaticDNS(t *testing.T) {
	model := dhcpModel{RangeStart: types.StringValue("192.168.4.10"), RangeEnd: types.StringValue("192.168.4.20")}

	settings := dhcpSettingsFromModel(model)

	if settings.DNSMode != omada.DNSModeAutomatic || settings.PrimaryDNS != "" {
		t.Errorf("settings = %+v, want automatic DNS", settings)
	}
}

func TestDHCPSettingsWithTwoDNSServersUseManualDNS(t *testing.T) {
	model := dhcpModel{DNSServers: []types.String{types.StringValue("192.168.2.22"), types.StringValue("192.168.4.22")}}

	settings := dhcpSettingsFromModel(model)

	if settings.DNSMode != omada.DNSModeManual || settings.PrimaryDNS != "192.168.2.22" || settings.SecondaryDNS != "192.168.4.22" {
		t.Errorf("settings = %+v, want manual DNS with both servers", settings)
	}
}

func TestDHCPSettingsCoverTheWholeRangeInOnePool(t *testing.T) {
	model := dhcpModel{RangeStart: types.StringValue("192.168.4.10"), RangeEnd: types.StringValue("192.168.4.20")}

	settings := dhcpSettingsFromModel(model)

	wantPool := omada.AddressPool{Start: "192.168.4.10", End: "192.168.4.20"}
	if len(settings.RangePool) != 1 || settings.RangePool[0] != wantPool {
		t.Errorf("pool = %+v, want %+v", settings.RangePool, wantPool)
	}
}

func TestDHCPModelReadsManualDNSServersBack(t *testing.T) {
	settings := omada.DHCPSettings{DNSMode: omada.DNSModeManual, PrimaryDNS: "192.168.2.22", SecondaryDNS: "192.168.4.22"}

	model := dhcpModelFromSettings(settings)

	if len(model.DNSServers) != 2 || model.DNSServers[1].ValueString() != "192.168.4.22" {
		t.Errorf("dns servers = %v, want both servers", model.DNSServers)
	}
}

func TestDHCPModelLeavesDNSServersOutForAutomaticDNS(t *testing.T) {
	model := dhcpModelFromSettings(omada.DHCPSettings{DNSMode: omada.DNSModeAutomatic, PrimaryDNS: "ignored"})

	if model.DNSServers != nil {
		t.Errorf("dns servers = %v, want none", model.DNSServers)
	}
}

func TestVLANNetworkRejectsDHCPSettings(t *testing.T) {
	plan := networkModel{Purpose: types.StringValue(vlanOnlyPurpose), DHCP: &dhcpModel{}}

	diagnostics := validateNetworkPurpose(plan)

	if !diagnostics.HasError() {
		t.Error("want an error for a vlan network with dhcp settings")
	}
}

func TestInterfaceNetworkRequiresDHCPSettings(t *testing.T) {
	plan := networkModel{Purpose: types.StringValue(interfacePurpose)}

	diagnostics := validateNetworkPurpose(plan)

	if !diagnostics.HasError() {
		t.Error("want an error for an interface network without dhcp settings")
	}
}

func TestUnknownPurposeIsRejected(t *testing.T) {
	diagnostics := validateNetworkPurpose(networkModel{Purpose: types.StringValue("bridge")})

	if !diagnostics.HasError() {
		t.Error("want an error for an unknown purpose")
	}
}

func TestVLANNetworkWithoutDHCPIsValid(t *testing.T) {
	diagnostics := validateNetworkPurpose(networkModel{Purpose: types.StringValue(vlanOnlyPurpose)})

	if diagnostics.HasError() {
		t.Errorf("unexpected error: %v", diagnostics)
	}
}

func TestNetworkSurvivesAModelRoundTrip(t *testing.T) {
	var diagnostics diag.Diagnostics
	original := omada.Network{
		ID: "n1", Name: "SERVER_LAN", Purpose: interfacePurpose, VLAN: 69, GatewaySubnet: "192.168.4.1/24",
		InterfaceIDs: []string{"2_a"},
		DHCP:         &omada.DHCPSettings{Enabled: true, RangeStart: "192.168.4.2", RangeEnd: "192.168.4.254", DNSMode: omada.DNSModeAutomatic, LeaseMinutes: 120},
	}

	model := modelFromNetwork(original, &diagnostics)
	result := networkFromModel(context.Background(), model, &diagnostics)

	if diagnostics.HasError() {
		t.Fatalf("diagnostics: %v", diagnostics)
	}
	if result.Name != original.Name || result.VLAN != original.VLAN || result.InterfaceIDs[0] != "2_a" || result.DHCP.LeaseMinutes != 120 {
		t.Errorf("result = %+v, want the original network", result)
	}
}

func TestVLANNetworkWithoutGatewaySubnetReadsBackAsNull(t *testing.T) {
	var diagnostics diag.Diagnostics

	model := modelFromNetwork(omada.Network{Purpose: vlanOnlyPurpose}, &diagnostics)

	if !model.GatewaySubnet.IsNull() || model.DHCP != nil {
		t.Errorf("model = %+v, want a null gateway subnet and no dhcp block", model)
	}
}
