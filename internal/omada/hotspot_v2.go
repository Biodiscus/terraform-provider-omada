package omada

const (
	hotspotV2SettingKey = "hotspotV2Setting"
	hotspotV2EnableKey  = "hotspotV2Enable"
)

// HotspotV2Settings covers the Hotspot 2.0 (Passpoint) part of an SSID. PLMN ids, roaming consortium OIs and the HESSID stay as the controller has them.
type HotspotV2Settings struct {
	IsEnabled            bool             `json:"hotspotV2Enable"`
	NetworkType          int64            `json:"networkType"`
	OperatorDomain       string           `json:"operatorDomain"`
	OperatorFriendlyName string           `json:"operatorFriendly"`
	DGAF                 bool             `json:"dgaf"`
	HasInternet          bool             `json:"internet"`
	AvailabilityIPv4     int64            `json:"availabilityIpv4"`
	AvailabilityIPv6     int64            `json:"availabilityIpv6"`
	Venue                HotspotV2Venue   `json:"venueInfo"`
	Realms               []HotspotV2Realm `json:"realmList"`
}

type HotspotV2Venue struct {
	Group int64  `json:"group"`
	Type  int64  `json:"type"`
	Name  string `json:"name"`
}

type HotspotV2Realm struct {
	Name       string      `json:"name"`
	Encoding   int64       `json:"encoding"`
	EAPMethods []EAPMethod `json:"eap"`
}

type EAPMethod struct {
	Method     int64          `json:"method"`
	Parameters []EAPParameter `json:"param"`
}

type EAPParameter struct {
	ID    int64 `json:"id"`
	Value int64 `json:"value"`
}

// Leaving the settings out of an update switches Hotspot 2.0 off but keeps what was configured, as the controller does.
func disableHotspotV2WhenNotManaged(body object, ssid SSID) {
	setting, hasSetting := body[hotspotV2SettingKey].(map[string]any)
	if ssid.HotspotV2 == nil && hasSetting {
		setting[hotspotV2EnableKey] = false
	}
}
