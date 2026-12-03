package omada

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const (
	fakeCertificatePEM = "FAKE-CERTIFICATE-PEM"
	fakePrivateKeyPEM  = "FAKE-PRIVATE-KEY-PEM"
)

func certificateProfilesPathForTest(path string) string {
	return fmt.Sprintf("/openapi/v1/%s/sites/%s/%s", testOmadacID, testSiteID, path)
}

func certificateFilesPathForTest(path string) string {
	return fmt.Sprintf("/openapi/v1/%s/files/sites/%s/%s", testOmadacID, testSiteID, path)
}

func listsCertificateProfiles(controller *fakeController, profiles ...map[string]any) {
	controller.handlers["GET "+certificateProfilesPathForTest(certificateProfilesPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": len(profiles), "data": profiles}, 0
	}
}

func receivedRequests(controller *fakeController) []string {
	var received []string
	for _, request := range controller.requests {
		received = append(received, request.Method+" "+request.Path)
	}
	return received
}

func TestCreateCertificateUploadsTheCAFileAndReturnsTheIdFromTheResponse(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+certificateFilesPathForTest(certificateProfilesPath+"/ca-cert")] = func(*http.Request) (any, int) {
		return map[string]string{"caCertFileId": "file1"}, 0
	}
	controller.handlers["POST "+certificateProfilesPathForTest(certificateProfilesPath)] = func(*http.Request) (any, int) {
		return "profile1", 0
	}

	id, err := client.CreateCertificate(context.Background(), Certificate{Name: "hub-ca", Type: CertificateTypeCA, CertificatePEM: fakeCertificatePEM})

	if err != nil || id != "profile1" {
		t.Fatalf("id = %q, err = %v, want profile1", id, err)
	}
	upload := controller.requests[len(controller.requests)-2]
	if !strings.Contains(upload.Body, fakeCertificatePEM) || !strings.Contains(upload.Body, `{"fileName":"hub-ca.pem"}`) {
		t.Errorf("upload body = %q, want the file and its name", upload.Body)
	}
	var profile map[string]any
	json.Unmarshal([]byte(controller.lastRequest().Body), &profile)
	want := map[string]any{"name": "hub-ca", "type": float64(0), "format": float64(0), "caCertFileId": "file1"}
	if !reflect.DeepEqual(profile, want) {
		t.Errorf("profile = %v, want %v", profile, want)
	}
}

func TestCreateCertificateUploadsTheClientCertificateAndKeyButSendsOnlyTheirIds(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+certificateFilesPathForTest(certificateProfilesPath+"/client-cert")] = func(*http.Request) (any, int) {
		return map[string]string{"clientCertFileId": "cert1"}, 0
	}
	controller.handlers["POST "+certificateFilesPathForTest(certificateProfilesPath+"/client-private-key")] = func(*http.Request) (any, int) {
		return map[string]string{"privateKeyFileId": "key1"}, 0
	}
	controller.handlers["POST "+certificateProfilesPathForTest(certificateProfilesPath)] = func(*http.Request) (any, int) {
		return "profile1", 0
	}

	_, err := client.CreateCertificate(context.Background(), Certificate{
		Name: "hub-client", Type: CertificateTypeClient, CertificatePEM: fakeCertificatePEM, PrivateKeyPEM: fakePrivateKeyPEM,
	})

	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var profile map[string]any
	json.Unmarshal([]byte(controller.lastRequest().Body), &profile)
	want := map[string]any{
		"name": "hub-client", "type": float64(1), "format": float64(0),
		"clientCertFileId": "cert1", "privateKeyFileId": "key1", "privateKeyPassword": "",
	}
	if !reflect.DeepEqual(profile, want) {
		t.Errorf("profile = %v, want %v", profile, want)
	}
}

func TestCreateCertificateFailsWhenTheControllerRejectsTheFile(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+certificateFilesPathForTest(certificateProfilesPath+"/ca-cert")] = func(*http.Request) (any, int) {
		return nil, -33797
	}

	_, err := client.CreateCertificate(context.Background(), Certificate{Name: "hub-ca", Type: CertificateTypeCA, CertificatePEM: "not a certificate"})

	var apiError *APIError
	if !errors.As(err, &apiError) || apiError.Code != -33797 {
		t.Fatalf("error = %v, want an APIError with code -33797", err)
	}
}

func TestGetCertificateReadsTheProfileFromTheListAndSendsTheOpenAPIRequestSource(t *testing.T) {
	controller, client := newFakeController(t)
	var requestSource, query string
	controller.handlers["GET "+certificateProfilesPathForTest(certificateProfilesPath)] = func(request *http.Request) (any, int) {
		requestSource, query = request.Header.Get(requestSourceHeader), request.URL.RawQuery
		return map[string]any{"totalRows": 2, "data": []map[string]any{
			{"id": "p1", "name": "hub-ca", "type": 0, "caCertFileId": "file1"},
			{"id": "p2", "name": "hub-client", "type": 1, "clientCertFileId": "cert1", "privateKeyFileId": "key1"},
		}}, 0
	}

	certificate, err := client.GetCertificate(context.Background(), "p2")

	want := Certificate{ID: "p2", Name: "hub-client", Type: CertificateTypeClient}
	if err != nil || certificate != want {
		t.Fatalf("certificate = %+v, err = %v, want %+v", certificate, err, want)
	}
	if requestSource != requestSourceValue || query != "page=1&pageSize=100" {
		t.Errorf("request source = %q, query = %q, want the web-local source and the page parameters", requestSource, query)
	}
}

func TestGetCertificateReturnsNotFoundForAnUnknownId(t *testing.T) {
	controller, client := newFakeController(t)
	listsCertificateProfiles(controller, map[string]any{"id": "p1", "name": "hub-ca"})

	_, err := client.GetCertificate(context.Background(), "missing")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestFindCertificateIDReturnsTheIdOfTheNamedCertificate(t *testing.T) {
	controller, client := newFakeController(t)
	listsCertificateProfiles(controller, map[string]any{"id": "p1", "name": "hub-ca"}, map[string]any{"id": "p2", "name": "hub-client"})

	id, err := client.FindCertificateID(context.Background(), "hub-client")

	if err != nil || id != "p2" {
		t.Fatalf("id = %q, err = %v, want p2", id, err)
	}
}

func TestFindCertificateIDReturnsNotFoundForAnUnknownName(t *testing.T) {
	controller, client := newFakeController(t)
	listsCertificateProfiles(controller)

	_, err := client.FindCertificateID(context.Background(), "missing")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestUpdateCertificateUploadsTheNewFileBeforeItRemovesTheOldOne(t *testing.T) {
	controller, client := newFakeController(t)
	listsCertificateProfiles(controller, map[string]any{"id": "p1", "name": "hub-ca", "type": 0, "caCertFileId": "old-file"})
	controller.handlers["POST "+certificateFilesPathForTest(certificateProfilesPath+"/ca-cert")] = func(*http.Request) (any, int) {
		return map[string]string{"caCertFileId": "new-file"}, 0
	}
	controller.handlers["POST "+certificateProfilesPathForTest(certificateProfilesPath+"/p1")] = func(*http.Request) (any, int) { return nil, 0 }
	controller.handlers["POST "+certificateProfilesPathForTest(certificateProfilesPath+"/delete-file")] = func(*http.Request) (any, int) {
		return nil, 0
	}

	err := client.UpdateCertificate(context.Background(), "p1", Certificate{Name: "hub-ca", Type: CertificateTypeCA, CertificatePEM: fakeCertificatePEM})

	if err != nil {
		t.Fatalf("update: %v", err)
	}
	wantOrder := []string{
		"GET " + certificateProfilesPathForTest(certificateProfilesPath),
		"POST " + certificateFilesPathForTest(certificateProfilesPath+"/ca-cert"),
		"POST " + certificateProfilesPathForTest(certificateProfilesPath+"/p1"),
		"POST " + certificateProfilesPathForTest(certificateProfilesPath+"/delete-file"),
	}
	received := receivedRequests(controller)
	if !reflect.DeepEqual(received[len(received)-4:], wantOrder) {
		t.Errorf("requests = %v, want %v", received[len(received)-4:], wantOrder)
	}
	if controller.lastRequest().Body != `{"fileId":"old-file"}` {
		t.Errorf("removed file = %q, want the old file", controller.lastRequest().Body)
	}
}

func TestDeleteCertificateReturnsTheControllerErrorWhenARadiusProfileStillUsesIt(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["DELETE "+certificateProfilesPathForTest(certificateProfilesPath+"/p1")] = func(*http.Request) (any, int) {
		return nil, -33845
	}

	err := client.DeleteCertificate(context.Background(), "p1")

	var apiError *APIError
	if !errors.As(err, &apiError) || apiError.Code != -33845 {
		t.Fatalf("error = %v, want an APIError with code -33845", err)
	}
}
