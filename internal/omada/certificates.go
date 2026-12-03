package omada

import (
	"context"
	"fmt"
	"net/http"
)

const (
	certificateProfilesPath = "setting/profiles/cert-profiles"
	// The controller allows 16 certificate profiles per site, so one page of this size holds all of them.
	certificateListQuery = "?page=1&pageSize=100"
	x509Format           = 0
)

type CertificateType int

const (
	CertificateTypeCA     CertificateType = 0
	CertificateTypeClient CertificateType = 1
)

// Certificate is a certificate profile. The controller never returns the PEM text or the private key.
type Certificate struct {
	ID             string
	Name           string
	Type           CertificateType
	CertificatePEM string
	PrivateKeyPEM  string
}

type certificateProfile struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Type             CertificateType `json:"type"`
	CACertFileID     string          `json:"caCertFileId"`
	ClientCertFileID string          `json:"clientCertFileId"`
	PrivateKeyFileID string          `json:"privateKeyFileId"`
}

// certificateFileKind is one of the three upload endpoints and the field that holds the new file's id in its response.
type certificateFileKind struct {
	path    string
	idField string
}

var (
	caCertificateFile     = certificateFileKind{path: "ca-cert", idField: "caCertFileId"}
	clientCertificateFile = certificateFileKind{path: "client-cert", idField: "clientCertFileId"}
	privateKeyFile        = certificateFileKind{path: "client-private-key", idField: "privateKeyFileId"}
)

func (profile certificateProfile) fileIDs() []string {
	var fileIDs []string
	for _, fileID := range []string{profile.CACertFileID, profile.ClientCertFileID, profile.PrivateKeyFileID} {
		if fileID != "" {
			fileIDs = append(fileIDs, fileID)
		}
	}
	return fileIDs
}

func (client *Client) CreateCertificate(ctx context.Context, certificate Certificate) (string, error) {
	body, err := client.uploadCertificate(ctx, certificate)
	if err != nil {
		return "", err
	}

	var id string
	if err := client.send(ctx, http.MethodPost, client.openAPISiteURL(certificateProfilesPath), body, &id); err != nil {
		return "", fmt.Errorf("create certificate profile %q: %w", certificate.Name, err)
	}
	return id, nil
}

func (client *Client) GetCertificate(ctx context.Context, id string) (Certificate, error) {
	profile, err := client.findCertificateProfile(ctx, id)
	if err != nil {
		return Certificate{}, fmt.Errorf("read certificate profile: %w", err)
	}
	return Certificate{ID: profile.ID, Name: profile.Name, Type: profile.Type}, nil
}

// UpdateCertificate uploads the new files first, so a failed upload leaves the profile as it was.
func (client *Client) UpdateCertificate(ctx context.Context, id string, certificate Certificate) error {
	current, err := client.findCertificateProfile(ctx, id)
	if err != nil {
		return fmt.Errorf("read certificate profile before update: %w", err)
	}
	body, err := client.uploadCertificate(ctx, certificate)
	if err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPost, client.openAPISiteURL(certificateProfilesPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update certificate profile %q: %w", certificate.Name, err)
	}
	return client.removeCertificateFiles(ctx, current.fileIDs())
}

func (client *Client) DeleteCertificate(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.openAPISiteURL(certificateProfilesPath+"/"+id)); err != nil {
		return fmt.Errorf("delete certificate profile: %w", err)
	}
	return nil
}

func (client *Client) FindCertificateID(ctx context.Context, name string) (string, error) {
	profiles, err := client.listCertificateProfiles(ctx)
	if err != nil {
		return "", fmt.Errorf("find certificate profile %q: %w", name, err)
	}
	for _, profile := range profiles {
		if profile.Name == name {
			return profile.ID, nil
		}
	}
	return "", fmt.Errorf("find certificate profile %q: %w", name, ErrNotFound)
}

func (client *Client) findCertificateProfile(ctx context.Context, id string) (certificateProfile, error) {
	profiles, err := client.listCertificateProfiles(ctx)
	if err != nil {
		return certificateProfile{}, err
	}
	for _, profile := range profiles {
		if profile.ID == id {
			return profile, nil
		}
	}
	return certificateProfile{}, fmt.Errorf("id %q: %w", id, ErrNotFound)
}

func (client *Client) listCertificateProfiles(ctx context.Context) ([]certificateProfile, error) {
	var profiles page[certificateProfile]
	if err := client.send(ctx, http.MethodGet, client.openAPISiteURL(certificateProfilesPath+certificateListQuery), nil, &profiles); err != nil {
		return nil, err
	}
	return profiles.Data, nil
}

// uploadCertificate uploads the files of the certificate and returns the profile body that refers to them.
func (client *Client) uploadCertificate(ctx context.Context, certificate Certificate) (map[string]any, error) {
	body := map[string]any{"name": certificate.Name, "type": certificate.Type, "format": x509Format}

	if certificate.Type == CertificateTypeCA {
		fileID, err := client.uploadCertificateFile(ctx, caCertificateFile, certificate.Name+".pem", certificate.CertificatePEM)
		if err != nil {
			return nil, err
		}
		body[caCertificateFile.idField] = fileID
		return body, nil
	}

	certificateFileID, err := client.uploadCertificateFile(ctx, clientCertificateFile, certificate.Name+".pem", certificate.CertificatePEM)
	if err != nil {
		return nil, err
	}
	privateKeyFileID, err := client.uploadCertificateFile(ctx, privateKeyFile, certificate.Name+".key", certificate.PrivateKeyPEM)
	if err != nil {
		return nil, err
	}
	body[clientCertificateFile.idField] = certificateFileID
	body[privateKeyFile.idField] = privateKeyFileID
	body["privateKeyPassword"] = ""
	return body, nil
}

func (client *Client) uploadCertificateFile(ctx context.Context, kind certificateFileKind, fileName string, content string) (string, error) {
	var uploaded map[string]string
	upload := fileUpload{FileName: fileName, Content: []byte(content)}
	if err := client.send(ctx, http.MethodPost, client.openAPIFilesURL(certificateProfilesPath+"/"+kind.path), upload, &uploaded); err != nil {
		return "", fmt.Errorf("upload %s: %w", fileName, err)
	}
	fileID := uploaded[kind.idField]
	if fileID == "" {
		return "", fmt.Errorf("upload %s: the controller returned no %s", fileName, kind.idField)
	}
	return fileID, nil
}

func (client *Client) removeCertificateFiles(ctx context.Context, fileIDs []string) error {
	for _, fileID := range fileIDs {
		body := map[string]string{"fileId": fileID}
		if err := client.send(ctx, http.MethodPost, client.openAPISiteURL(certificateProfilesPath+"/delete-file"), body, nil); err != nil {
			return fmt.Errorf("remove replaced certificate file: %w", err)
		}
	}
	return nil
}
