package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/Biodiscus/terraform-provider-omada/internal/omada"
)

func TestCertificateSendsTheClientCertificateAndKeyFromTheModel(t *testing.T) {
	model := certificateModel{
		Name: types.StringValue("hub-client"), Type: types.StringValue("client"),
		Certificate: types.StringValue("CERT-PEM"), PrivateKey: types.StringValue("KEY-PEM"),
	}
	var diagnostics diag.Diagnostics

	certificate := certificateFromModel(model, &diagnostics)

	want := omada.Certificate{Name: "hub-client", Type: omada.CertificateTypeClient, CertificatePEM: "CERT-PEM", PrivateKeyPEM: "KEY-PEM"}
	if diagnostics.HasError() || certificate != want {
		t.Errorf("certificate = %+v, diagnostics = %v, want %+v", certificate, diagnostics, want)
	}
}

func TestCertificateSendsTheCAFromTheModel(t *testing.T) {
	model := certificateModel{
		Name: types.StringValue("hub-ca"), Type: types.StringValue("ca"),
		Certificate: types.StringValue("CERT-PEM"), PrivateKey: types.StringNull(),
	}
	var diagnostics diag.Diagnostics

	certificate := certificateFromModel(model, &diagnostics)

	want := omada.Certificate{Name: "hub-ca", Type: omada.CertificateTypeCA, CertificatePEM: "CERT-PEM"}
	if diagnostics.HasError() || certificate != want {
		t.Errorf("certificate = %+v, diagnostics = %v, want %+v", certificate, diagnostics, want)
	}
}

func TestCertificateRejectsAnInvalidTypeAndAKeyThatDoesNotFitTheType(t *testing.T) {
	cases := map[string]certificateModel{
		"unknown type":         {Type: types.StringValue("server"), PrivateKey: types.StringNull()},
		"CA with a key":        {Type: types.StringValue("ca"), PrivateKey: types.StringValue("KEY-PEM")},
		"client without a key": {Type: types.StringValue("client"), PrivateKey: types.StringNull()},
	}
	for name, model := range cases {
		var diagnostics diag.Diagnostics

		certificateFromModel(model, &diagnostics)

		if !diagnostics.HasError() {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestCertificateKeepsTheCertificateAndKeyFromTheEarlierState(t *testing.T) {
	earlierState := certificateModel{Certificate: types.StringValue("CERT-PEM"), PrivateKey: types.StringValue("KEY-PEM")}
	certificate := omada.Certificate{ID: "p1", Name: "hub-client", Type: omada.CertificateTypeClient}

	model := modelFromCertificate(certificate, earlierState)

	if model.Certificate.ValueString() != "CERT-PEM" || model.PrivateKey.ValueString() != "KEY-PEM" {
		t.Errorf("model = %+v, want the certificate and key from the earlier state", model)
	}
	if model.ID.ValueString() != "p1" || model.Name.ValueString() != "hub-client" || model.Type.ValueString() != "client" {
		t.Errorf("model = %+v, want id, name and type from the controller", model)
	}
}
