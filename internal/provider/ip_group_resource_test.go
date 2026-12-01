package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

func ipGroupModelWith(t *testing.T, addresses []string, ports []string) ipGroupModel {
	t.Helper()
	var diagnostics diag.Diagnostics
	model := ipGroupModel{Name: types.StringValue("group"), IPAddresses: setFromStrings(addresses, &diagnostics), Ports: types.SetNull(types.StringType)}
	if ports != nil {
		model.Ports = setFromStrings(ports, &diagnostics)
	}
	return model
}

func TestIPGroupSplitsCIDRIntoAddressAndMask(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := ipGroupModelWith(t, []string{"192.168.4.0/24"}, nil)

	group := ipGroupFromModel(t.Context(), model, &diagnostics)

	want := omada.IPRange{IP: "192.168.4.0", Mask: 24}
	if diagnostics.HasError() || len(group.IPList) != 1 || group.IPList[0] != want {
		t.Errorf("group = %+v, diagnostics = %v, want %+v", group, diagnostics, want)
	}
}

func TestIPGroupKeepsHostBitsOfTheAddress(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := ipGroupModelWith(t, []string{"192.168.3.1/24"}, nil)

	group := ipGroupFromModel(t.Context(), model, &diagnostics)

	if group.IPList[0].IP != "192.168.3.1" {
		t.Errorf("ip = %q, want the address exactly as written", group.IPList[0].IP)
	}
}

func TestIPGroupRejectsAddressesThatAreNotIPv4CIDR(t *testing.T) {
	for _, address := range []string{"192.168.4.7", "fd00::/64", "not-an-address"} {
		var diagnostics diag.Diagnostics
		model := ipGroupModelWith(t, []string{address}, nil)

		ipGroupFromModel(t.Context(), model, &diagnostics)

		if !diagnostics.HasError() {
			t.Errorf("%q: want an error", address)
		}
	}
}

func TestIPGroupWithPortsIsAnIPPortGroup(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := ipGroupModelWith(t, []string{"192.168.2.22/32"}, []string{"53"})

	group := ipGroupFromModel(t.Context(), model, &diagnostics)

	if group.Type != omada.IPPortGroupType || group.PortList[0] != "53" {
		t.Errorf("group = %+v, want an IP-port group with port 53", group)
	}
}

func TestIPGroupWithoutPortsIsAnIPGroup(t *testing.T) {
	var diagnostics diag.Diagnostics
	model := ipGroupModelWith(t, []string{"192.168.2.22/32"}, nil)

	group := ipGroupFromModel(t.Context(), model, &diagnostics)

	if group.Type != omada.IPGroupType || group.PortList != nil {
		t.Errorf("group = %+v, want an IP group without ports", group)
	}
}

func TestIPGroupWithoutPortsReadsBackWithNullPorts(t *testing.T) {
	var diagnostics diag.Diagnostics
	group := omada.IPGroup{ID: "g1", Name: "group", IPList: []omada.IPRange{{IP: "192.168.2.22", Mask: 32}}}

	model := modelFromIPGroup(group, &diagnostics)

	if !model.Ports.IsNull() || len(model.IPAddresses.Elements()) != 1 {
		t.Errorf("model = %+v, want null ports and one address", model)
	}
}
