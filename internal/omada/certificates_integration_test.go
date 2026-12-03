package omada

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"testing"
	"time"
)

const rsaKeyBits = 2048

func TestIntegrationCertificates(t *testing.T) {
	client := newIntegrationClient(t)
	ctx := context.Background()

	caPEM, _ := newTestCertificate(t, integrationPrefix+"ca")
	caID, err := client.CreateCertificate(ctx, Certificate{Name: integrationPrefix + "ca", Type: CertificateTypeCA, CertificatePEM: caPEM})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteCertificate(ctx, caID) })

	clientPEM, clientKeyPEM := newTestCertificate(t, integrationPrefix+"client")
	clientID, err := client.CreateCertificate(ctx, Certificate{
		Name: integrationPrefix + "client", Type: CertificateTypeClient, CertificatePEM: clientPEM, PrivateKeyPEM: clientKeyPEM,
	})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteCertificate(ctx, clientID) })

	foundID, err := client.FindCertificateID(ctx, integrationPrefix+"ca")
	requireNoError(t, err)
	readCA, err := client.GetCertificate(ctx, caID)
	requireNoError(t, err)
	if foundID != caID || readCA.Name != integrationPrefix+"ca" || readCA.Type != CertificateTypeCA {
		t.Errorf("found id = %q, certificate = %+v, want the CA %q", foundID, readCA, caID)
	}

	newCAPEM, _ := newTestCertificate(t, integrationPrefix+"ca-renewed")
	requireNoError(t, client.UpdateCertificate(ctx, caID, Certificate{Name: integrationPrefix + "ca-renamed", Type: CertificateTypeCA, CertificatePEM: newCAPEM}))
	renamedCA, err := client.GetCertificate(ctx, caID)
	requireNoError(t, err)
	if renamedCA.ID != caID || renamedCA.Name != integrationPrefix+"ca-renamed" {
		t.Errorf("updated CA = %+v, want the same id with the new name", renamedCA)
	}

	newClientPEM, newClientKeyPEM := newTestCertificate(t, integrationPrefix+"client-renewed")
	requireNoError(t, client.UpdateCertificate(ctx, clientID, Certificate{
		Name: integrationPrefix + "client", Type: CertificateTypeClient, CertificatePEM: newClientPEM, PrivateKeyPEM: newClientKeyPEM,
	}))

	radiusID, err := client.CreateRadiusProfile(ctx, RadiusProfile{
		Name: integrationPrefix + "radsec",
		AuthenticationHost: RadiusServer{
			Host: "192.0.2.10", Port: 2083, Secret: "radsec", RadSecEnabled: true, CACertificateID: caID, ClientCertificateID: clientID,
		},
	})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteRadiusProfile(ctx, radiusID) })

	var apiError *APIError
	if err := client.DeleteCertificate(ctx, caID); !errors.As(err, &apiError) {
		t.Errorf("delete of a certificate in use: error = %v, want an APIError from the controller", err)
	}
}

func newTestCertificate(t *testing.T, commonName string) (certificatePEM string, privateKeyPEM string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, rsaKeyBits)
	requireNoError(t, err)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	certificateDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	requireNoError(t, err)
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	requireNoError(t, err)

	certificatePEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificateDER}))
	privateKeyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
	return certificatePEM, privateKeyPEM
}
