package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

func TestPortForwardSurvivesAModelRoundTrip(t *testing.T) {
	var diagnostics diag.Diagnostics
	original := omada.PortForward{
		ID: "f1", Name: "RadSec", Enabled: true, Source: omada.LimitedAddressSource, LimitedAddresses: []string{"10.0.0.0/8"},
		ExternalPort: "2083", ForwardIP: "192.168.4.7", ForwardPort: "2083", Protocol: omada.UDPForwarded, WANPortIDs: []string{"w1"},
	}

	result := forwardFromModel(t.Context(), modelFromForward(original, &diagnostics), &diagnostics)

	if diagnostics.HasError() {
		t.Fatalf("diagnostics: %v", diagnostics)
	}
	original.ID = ""
	if result.Name != original.Name || result.Source != original.Source || result.Protocol != original.Protocol ||
		result.ExternalPort != original.ExternalPort || result.ForwardIP != original.ForwardIP ||
		result.LimitedAddresses[0] != "10.0.0.0/8" || result.WANPortIDs[0] != "w1" {
		t.Errorf("result = %+v, want %+v", result, original)
	}
}

func TestPortForwardWithoutLimitedAddressesAcceptsAnySource(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := modelFromForward(omada.PortForward{Name: "HTTP", Protocol: omada.TCPForwarded}, &diagnostics)

	forward := forwardFromModel(t.Context(), model, &diagnostics)

	if forward.Source != omada.AnyAddressSource {
		t.Errorf("source = %d, want %d", forward.Source, omada.AnyAddressSource)
	}
}

func TestForwardProtocolNameMapsToTheControllerNumber(t *testing.T) {
	var diagnostics diag.Diagnostics

	all := forwardProtocolNumber(allProtocolsName, &diagnostics)
	tcp := forwardProtocolNumber(tcpProtocolName, &diagnostics)
	udp := forwardProtocolNumber(udpProtocolName, &diagnostics)

	if all != 0 || tcp != 1 || udp != 2 || diagnostics.HasError() {
		t.Errorf("all = %d, tcp = %d, udp = %d, diagnostics = %v", all, tcp, udp, diagnostics)
	}
}

func TestUnknownForwardProtocolIsRejected(t *testing.T) {
	var diagnostics diag.Diagnostics

	forwardProtocolNumber("sctp", &diagnostics)

	if !diagnostics.HasError() {
		t.Error("want an error for an unknown protocol")
	}
}
