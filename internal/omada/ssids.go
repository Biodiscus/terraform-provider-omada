package omada

import (
	"context"
	"fmt"
	"net/http"
)

const (
	ssidsPathFormat = "setting/wlans/%s/ssids"

	OpenSecurity       = 0
	EnterpriseSecurity = 2
	PersonalSecurity   = 3

	Band24GHz = 1
	Band5GHz  = 2

	PMFRequired = 1
	PMFOptional = 2
	PMFDisabled = 3

	DefaultVLANMode = 0
	CustomVLANMode  = 1
	VLANIDSource    = 1

	wpa2Version      = 2
	aesEncryption    = 3
	defaultNASIDMode = 0
)

type SSID struct {
	ID          string             `json:"id,omitempty"`
	Name        string             `json:"name"`
	Band        int64              `json:"band"`
	Security    int64              `json:"security"`
	IsBroadcast bool               `json:"broadcast"`
	PMFMode     int64              `json:"pmfMode,omitempty"`
	Personal    *PersonalSettings  `json:"pskSetting,omitempty"`
	Enterprise  *EnterpriseSetting `json:"wpaSetting,omitempty"`
	VLAN        VLANSettings       `json:"vlanSetting"`
	ClientLimit RateLimitReference `json:"rateLimit"`
	SSIDLimit   RateLimitReference `json:"ssidRateLimit"`
	HotspotV2   *HotspotV2Settings `json:"hotspotV2Setting,omitempty"`
}

type PersonalSettings struct {
	Passphrase   string `json:"securityKey"`
	Version      int64  `json:"versionPsk"`
	Encryption   int64  `json:"encryptionPsk"`
	IsGikRekeyOn bool   `json:"gikRekeyPskEnable"`
}

type EnterpriseSetting struct {
	RadiusProfileID string `json:"radiusProfileId"`
	Version         int64  `json:"versionEnt"`
	Encryption      int64  `json:"encryptionEnt"`
	IsGikRekeyOn    bool   `json:"gikRekeyEnable"`
	NASIDMode       int64  `json:"mode"`
}

type VLANSettings struct {
	Mode         int64             `json:"mode"`
	CustomConfig *CustomVLANConfig `json:"customConfig,omitempty"`
}

type CustomVLANConfig struct {
	Source int64 `json:"customMode"`
	VLANID int64 `json:"vlanId"`
}

type RateLimitReference struct {
	ProfileID string `json:"rateLimitId"`
}

func NewPersonalSettings(passphrase string) *PersonalSettings {
	return &PersonalSettings{Passphrase: passphrase, Version: wpa2Version, Encryption: aesEncryption}
}

func NewEnterpriseSetting(radiusProfileID string) *EnterpriseSetting {
	return &EnterpriseSetting{RadiusProfileID: radiusProfileID, Version: wpa2Version, Encryption: aesEncryption, NASIDMode: defaultNASIDMode}
}

type createdSSID struct {
	ID string `json:"ssidId"`
}

// The controller refuses a new SSID unless these switches are present.
func newSSIDDefaults() object {
	return object{"macFilterEnable": false, "wlanScheduleEnable": false, "guestNetEnable": false}
}

func (client *Client) CreateSSID(ctx context.Context, wlanGroupID string, ssid SSID) (string, error) {
	body, err := overlay(newSSIDDefaults(), ssid)
	if err != nil {
		return "", err
	}

	var created createdSSID
	if err := client.send(ctx, http.MethodPost, client.ssidsURL(wlanGroupID), body, &created); err != nil {
		return "", fmt.Errorf("create SSID %q: %w", ssid.Name, err)
	}
	return created.ID, nil
}

func (client *Client) GetSSID(ctx context.Context, wlanGroupID string, id string) (SSID, error) {
	var ssid SSID
	current, err := client.findObject(ctx, client.ssidsURL(wlanGroupID), "id", id)
	if err != nil {
		return ssid, fmt.Errorf("read SSID: %w", err)
	}
	return ssid, decodeObject(current, &ssid)
}

func (client *Client) UpdateSSID(ctx context.Context, wlanGroupID string, id string, ssid SSID) error {
	current, err := client.findObject(ctx, client.ssidsURL(wlanGroupID), "id", id)
	if err != nil {
		return fmt.Errorf("read SSID before update: %w", err)
	}
	body, err := overlay(current, ssid)
	if err != nil {
		return err
	}
	dropSecuritySettingsThatNoLongerApply(body, ssid)
	disableHotspotV2WhenNotManaged(body, ssid)

	if err := client.send(ctx, http.MethodPatch, client.ssidsURL(wlanGroupID)+"/"+id, body, nil); err != nil {
		return fmt.Errorf("update SSID %q: %w", ssid.Name, err)
	}
	return nil
}

func (client *Client) DeleteSSID(ctx context.Context, wlanGroupID string, id string) error {
	if err := client.deleteObject(ctx, client.ssidsURL(wlanGroupID)+"/"+id); err != nil {
		return fmt.Errorf("delete SSID: %w", err)
	}
	return nil
}

func dropSecuritySettingsThatNoLongerApply(body object, ssid SSID) {
	if ssid.Personal == nil {
		delete(body, "pskSetting")
	}
	if ssid.Enterprise == nil {
		delete(body, "wpaSetting")
	}
}

func (client *Client) ssidsURL(wlanGroupID string) string {
	return client.siteURL(fmt.Sprintf(ssidsPathFormat, wlanGroupID))
}
