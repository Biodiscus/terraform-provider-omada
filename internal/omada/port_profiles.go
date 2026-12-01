package omada

import (
	"context"
	"fmt"
	"net/http"
)

const (
	portProfilesPath = "setting/lan/profiles"

	customProfileType       = 2
	taggedNetworksSetting   = 0
	defaultSpanningPriority = 128
)

type PortProfile struct {
	ID                 string   `json:"id,omitempty"`
	Name               string   `json:"name"`
	PoE                int64    `json:"poe"`
	NativeNetworkID    string   `json:"nativeNetworkId"`
	TaggedNetworkIDs   []string `json:"tagNetworkIds"`
	UntaggedNetworkIDs []string `json:"untagNetworkIds"`
}

type createdProfile struct {
	ID string `json:"id"`
}

func (client *Client) CreatePortProfile(ctx context.Context, profile PortProfile) (string, error) {
	body, err := overlay(newPortProfileDefaults(), profile)
	if err != nil {
		return "", err
	}

	var created createdProfile
	if err := client.send(ctx, http.MethodPost, client.siteURL(portProfilesPath), body, &created); err != nil {
		return "", fmt.Errorf("create port profile %q: %w", profile.Name, err)
	}
	return created.ID, nil
}

func (client *Client) GetPortProfile(ctx context.Context, id string) (PortProfile, error) {
	var profile PortProfile
	current, err := client.findObject(ctx, client.siteURL(portProfilesPath), "id", id)
	if err != nil {
		return profile, fmt.Errorf("read port profile: %w", err)
	}
	return profile, decodeObject(current, &profile)
}

func (client *Client) UpdatePortProfile(ctx context.Context, id string, profile PortProfile) error {
	current, err := client.findObject(ctx, client.siteURL(portProfilesPath), "id", id)
	if err != nil {
		return fmt.Errorf("read port profile before update: %w", err)
	}
	body, err := overlay(current, profile)
	if err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPatch, client.siteURL(portProfilesPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update port profile %q: %w", profile.Name, err)
	}
	return nil
}

func (client *Client) DeletePortProfile(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(portProfilesPath+"/"+id)); err != nil {
		return fmt.Errorf("delete port profile: %w", err)
	}
	return nil
}

// The controller refuses to create a profile unless all of these settings are present.
func newPortProfileDefaults() object {
	return object{
		"type":               customProfileType,
		"networkTagsSetting": taggedNetworksSetting,
		"dot1x":              2,
		"spanningTreeEnable": false,
		"spanningTreeSetting": map[string]any{
			"priority": defaultSpanningPriority, "extPathCost": 0, "intPathCost": 0, "edgePort": false, "p2pLink": 0,
			"mcheck": false, "loopProtect": false, "rootProtect": false, "tcGuard": false, "bpduProtect": false,
			"bpduFilter": false, "bpduForward": true,
		},
		"lldpMedEnable": true, "topoNotifyEnable": false, "loopbackDetectEnable": false, "bandWidthCtrlType": 0,
		"dot1pPriority": 0, "trustMode": 0, "eeeEnable": false, "flowControlEnable": false,
		"portIsolationEnable": false, "voiceNetworkEnable": false, "voiceDscpEnable": false,
		"loopbackDetectVlanBasedEnable": false, "igmpFastLeaveEnable": false, "mldFastLeaveEnable": false,
		"dhcpL2RelaySettings": map[string]any{"enable": false},
	}
}
