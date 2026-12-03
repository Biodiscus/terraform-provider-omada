package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"

	"github.com/Biodiscus/terraform-provider-omada/internal/omada"
)

type hotspotV2Model struct {
	OperatorDomain       string              `tfsdk:"operator_domain"`
	OperatorFriendlyName string              `tfsdk:"operator_friendly_name"`
	NetworkType          int64               `tfsdk:"network_type"`
	HasInternet          bool                `tfsdk:"internet"`
	AvailabilityIPv4     int64               `tfsdk:"availability_ipv4"`
	AvailabilityIPv6     int64               `tfsdk:"availability_ipv6"`
	DGAF                 bool                `tfsdk:"dgaf"`
	VenueGroup           int64               `tfsdk:"venue_group"`
	VenueType            int64               `tfsdk:"venue_type"`
	VenueName            string              `tfsdk:"venue_name"`
	Realms               []hotspotRealmModel `tfsdk:"realms"`
}

type hotspotRealmModel struct {
	Name       string           `tfsdk:"name"`
	Encoding   int64            `tfsdk:"encoding"`
	EAPMethods []eapMethodModel `tfsdk:"eap_methods"`
}

type eapMethodModel struct {
	Method     int64               `tfsdk:"method"`
	Parameters []eapParameterModel `tfsdk:"params"`
}

type eapParameterModel struct {
	ID    int64 `tfsdk:"id"`
	Value int64 `tfsdk:"value"`
}

func hotspotV2Attribute() schema.Attribute {
	return schema.SingleNestedAttribute{
		Optional: true,
		Description: "Hotspot 2.0 (Passpoint). Leave out to switch it off. Numeric values are the codes of the 802.11u standard. " +
			"PLMN ids, roaming consortium OIs and the HESSID are not managed, and an existing SSID keeps them.",
		Attributes: map[string]schema.Attribute{
			"operator_domain":        schema.StringAttribute{Required: true, Description: "Domain name of the operator, for example example.org."},
			"operator_friendly_name": schema.StringAttribute{Required: true},
			"network_type":           schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0), Description: "Access network type: 0 private, 2 chargeable public, 3 free public."},
			"internet":               schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), Description: "Advertise that the network gives access to the internet."},
			"availability_ipv4":      schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(3), Description: "IPv4 address availability code: 0 not available, 1 public, 3 single NAT private."},
			"availability_ipv6":      schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0), Description: "IPv6 address availability code: 0 not available, 1 available."},
			"dgaf":                   schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false), Description: "The DGAF (downstream group-addressed forwarding) switch of the controller."},
			"venue_group":            schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
			"venue_type":             schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
			"venue_name":             schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
			"realms": schema.ListNestedAttribute{
				Required:    true,
				Description: "NAI realms of the identity providers this network accepts.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":     schema.StringAttribute{Required: true, Description: "Realm, for example example.org."},
						"encoding": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0), Description: "0 for RFC 4282, 1 for UTF-8."},
						"eap_methods": schema.ListNestedAttribute{
							Required: true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"method": schema.Int64Attribute{Required: true, Description: "EAP method code, for example 13 for EAP-TLS, 21 for EAP-TTLS or 25 for PEAP."},
									"params": schema.ListNestedAttribute{
										Optional: true,
										NestedObject: schema.NestedAttributeObject{
											Attributes: map[string]schema.Attribute{
												"id":    schema.Int64Attribute{Required: true, Description: "Authentication parameter type, for example 2 for non-EAP inner authentication."},
												"value": schema.Int64Attribute{Required: true},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func hotspotV2FromModel(model *hotspotV2Model) *omada.HotspotV2Settings {
	if model == nil {
		return nil
	}
	realms := make([]omada.HotspotV2Realm, 0, len(model.Realms))
	for _, realm := range model.Realms {
		realms = append(realms, hotspotRealmFromModel(realm))
	}
	return &omada.HotspotV2Settings{
		IsEnabled:            true,
		NetworkType:          model.NetworkType,
		OperatorDomain:       model.OperatorDomain,
		OperatorFriendlyName: model.OperatorFriendlyName,
		DGAF:                 model.DGAF,
		HasInternet:          model.HasInternet,
		AvailabilityIPv4:     model.AvailabilityIPv4,
		AvailabilityIPv6:     model.AvailabilityIPv6,
		Venue:                omada.HotspotV2Venue{Group: model.VenueGroup, Type: model.VenueType, Name: model.VenueName},
		Realms:               realms,
	}
}

func hotspotRealmFromModel(model hotspotRealmModel) omada.HotspotV2Realm {
	methods := make([]omada.EAPMethod, 0, len(model.EAPMethods))
	for _, method := range model.EAPMethods {
		parameters := make([]omada.EAPParameter, 0, len(method.Parameters))
		for _, parameter := range method.Parameters {
			parameters = append(parameters, omada.EAPParameter{ID: parameter.ID, Value: parameter.Value})
		}
		methods = append(methods, omada.EAPMethod{Method: method.Method, Parameters: parameters})
	}
	return omada.HotspotV2Realm{Name: model.Name, Encoding: model.Encoding, EAPMethods: methods}
}

func hotspotV2ModelFromSettings(settings *omada.HotspotV2Settings) *hotspotV2Model {
	if settings == nil || !settings.IsEnabled {
		return nil
	}
	realms := make([]hotspotRealmModel, 0, len(settings.Realms))
	for _, realm := range settings.Realms {
		realms = append(realms, hotspotRealmModelFromSettings(realm))
	}
	return &hotspotV2Model{
		OperatorDomain:       settings.OperatorDomain,
		OperatorFriendlyName: settings.OperatorFriendlyName,
		NetworkType:          settings.NetworkType,
		HasInternet:          settings.HasInternet,
		AvailabilityIPv4:     settings.AvailabilityIPv4,
		AvailabilityIPv6:     settings.AvailabilityIPv6,
		DGAF:                 settings.DGAF,
		VenueGroup:           settings.Venue.Group,
		VenueType:            settings.Venue.Type,
		VenueName:            settings.Venue.Name,
		Realms:               realms,
	}
}

func hotspotRealmModelFromSettings(realm omada.HotspotV2Realm) hotspotRealmModel {
	methods := make([]eapMethodModel, 0, len(realm.EAPMethods))
	for _, method := range realm.EAPMethods {
		methods = append(methods, eapMethodModel{Method: method.Method, Parameters: eapParameterModelsFromSettings(method.Parameters)})
	}
	return hotspotRealmModel{Name: realm.Name, Encoding: realm.Encoding, EAPMethods: methods}
}

// An empty list is read as null, because the params attribute is optional.
func eapParameterModelsFromSettings(parameters []omada.EAPParameter) []eapParameterModel {
	var models []eapParameterModel
	for _, parameter := range parameters {
		models = append(models, eapParameterModel{ID: parameter.ID, Value: parameter.Value})
	}
	return models
}
