package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/Biodiscus/terraform-provider-omada/internal/omada"
)

func TestRadiusProfileKeepsTheSecretFromTheEarlierState(t *testing.T) {
	profile := omada.RadiusProfile{
		ID: "r1", Name: "office", AuthenticationHost: omada.RadiusServer{Host: "192.168.2.15", Port: 1812, Secret: "******"},
	}

	model := modelFromRadiusProfile(profile, types.StringValue("real-secret"))

	if model.SharedSecret.ValueString() != "real-secret" || model.ServerHost.ValueString() != "192.168.2.15" {
		t.Errorf("model = %+v, want the secret from the earlier state", model)
	}
}

func TestRadiusProfileSendsTheServerSettingsFromTheModel(t *testing.T) {
	model := radiusProfileModel{
		Name: types.StringValue("office"), ServerHost: types.StringValue("10.0.0.5"), ServerPort: types.Int64Value(1812),
		SharedSecret: types.StringValue("s3cret"), VLANAssignment: types.BoolValue(true),
	}

	profile := radiusProfileFromModel(model)

	want := omada.RadiusServer{Host: "10.0.0.5", Port: 1812, Secret: "s3cret"}
	if profile.AuthenticationHost != want || !profile.VLANAssignment {
		t.Errorf("profile = %+v, want server %+v", profile, want)
	}
}

func TestRadiusProfileSendsAndReadsTheRadSecSettings(t *testing.T) {
	model := radiusProfileModel{
		Name: types.StringValue("office"), ServerHost: types.StringValue("radius.example.org"), ServerPort: types.Int64Value(2083),
		SharedSecret: types.StringValue("radsec"), VLANAssignment: types.BoolValue(false),
		RadSecEnabled: types.BoolValue(true), CACertificateID: types.StringValue("ca1"), ClientCertificateID: types.StringValue("client1"),
	}

	profile := radiusProfileFromModel(model)
	readBack := modelFromRadiusProfile(profile, model.SharedSecret)

	server := profile.AuthenticationHost
	if !server.RadSecEnabled || server.CACertificateID != "ca1" || server.ClientCertificateID != "client1" {
		t.Errorf("server = %+v, want the RadSec settings from the model", server)
	}
	if !readBack.RadSecEnabled.ValueBool() || readBack.CACertificateID.ValueString() != "ca1" || readBack.ClientCertificateID.ValueString() != "client1" {
		t.Errorf("readBack = %+v, want the RadSec settings from the profile", readBack)
	}
}
