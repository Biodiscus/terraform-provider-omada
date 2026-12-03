package omada

import (
	"context"
	"fmt"
	"net/http"
)

const (
	radiusProfilesPath          = "setting/radiusProfiles"
	defaultInterimUpdateSeconds = 600
)

// RadiusProfile covers one authentication server. Accounting, CoA and proxy settings stay as the controller has them.
type RadiusProfile struct {
	ID                 string       `json:"radiusProfileId,omitempty"`
	Name               string       `json:"name"`
	VLANAssignment     bool         `json:"wirelessVlanAssignment"`
	AuthenticationHost RadiusServer `json:"-"`
}

type RadiusServer struct {
	Host   string `json:"radiusServerIp"`
	Port   int64  `json:"radiusPort"`
	Secret string `json:"radiusPwd"`

	RadSecEnabled       bool   `json:"radSecEnable"`
	CACertificateID     string `json:"caCert,omitempty"`
	ClientCertificateID string `json:"clientCert,omitempty"`
}

func (client *Client) CreateRadiusProfile(ctx context.Context, profile RadiusProfile) (string, error) {
	body, err := overlay(newRadiusProfileDefaults(), profile)
	if err != nil {
		return "", err
	}
	if err := mergeFirstAuthServer(body, profile.AuthenticationHost); err != nil {
		return "", err
	}

	var created createdObject
	if err := client.send(ctx, http.MethodPost, client.siteURL(radiusProfilesPath), body, &created); err != nil {
		return "", fmt.Errorf("create RADIUS profile %q: %w", profile.Name, err)
	}
	return created.ID, nil
}

func (client *Client) GetRadiusProfile(ctx context.Context, id string) (RadiusProfile, error) {
	var profile RadiusProfile
	current, err := client.findObject(ctx, client.siteURL(radiusProfilesPath), "radiusProfileId", id)
	if err != nil {
		return profile, fmt.Errorf("read RADIUS profile: %w", err)
	}
	if err := decodeObject(current, &profile); err != nil {
		return profile, err
	}
	profile.AuthenticationHost, err = firstAuthServer(current)
	return profile, err
}

func (client *Client) UpdateRadiusProfile(ctx context.Context, id string, profile RadiusProfile) error {
	current, err := client.findObject(ctx, client.siteURL(radiusProfilesPath), "radiusProfileId", id)
	if err != nil {
		return fmt.Errorf("read RADIUS profile before update: %w", err)
	}
	body, err := overlay(current, profile)
	if err != nil {
		return err
	}
	if err := mergeFirstAuthServer(body, profile.AuthenticationHost); err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPatch, client.siteURL(radiusProfilesPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update RADIUS profile %q: %w", profile.Name, err)
	}
	return nil
}

func (client *Client) DeleteRadiusProfile(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(radiusProfilesPath+"/"+id)); err != nil {
		return fmt.Errorf("delete RADIUS profile: %w", err)
	}
	return nil
}

func newRadiusProfileDefaults() object {
	return object{
		"authServer":             []any{map[string]any{"radSecEnable": false}},
		"radiusAccountingEnable": false,
		"interimUpdateEnable":    false,
		"interimUpdateInterval":  defaultInterimUpdateSeconds,
	}
}

// mergeFirstAuthServer keeps the settings of the server this provider does not manage.
func mergeFirstAuthServer(body object, server RadiusServer) error {
	servers, _ := body["authServer"].([]any)
	if len(servers) == 0 {
		servers = []any{map[string]any{}}
	}
	first, isObject := servers[0].(map[string]any)
	if !isObject {
		return fmt.Errorf("RADIUS profile has an authentication server of an unexpected shape")
	}
	changes, err := overlay(object{}, server)
	if err != nil {
		return err
	}
	mergeInto(first, changes)
	servers[0] = first
	body["authServer"] = servers
	return nil
}

func firstAuthServer(source object) (RadiusServer, error) {
	var server RadiusServer
	servers, _ := source["authServer"].([]any)
	if len(servers) == 0 {
		return server, nil
	}
	first, isObject := servers[0].(map[string]any)
	if !isObject {
		return server, fmt.Errorf("RADIUS profile has an authentication server of an unexpected shape")
	}
	return server, decodeObject(first, &server)
}
