package omada

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"
)

const (
	integrationSwitch   = "OMADA_INTEGRATION_TESTS"
	integrationPrefix   = "it-"
	defaultNetworkName  = "Default"
	defaultNetworkRoute = "192.168.0.2"
)

// newIntegrationClient connects to the throwaway controller from compose.yaml. These tests change that controller,
// so they only run when OMADA_INTEGRATION_TESTS=1 and OMADA_URL, OMADA_USERNAME, OMADA_PASSWORD and OMADA_SITE are set.
func newIntegrationClient(t *testing.T) *Client {
	t.Helper()
	if os.Getenv(integrationSwitch) != "1" {
		t.Skipf("set %s=1 to run tests against the test controller", integrationSwitch)
	}
	client, err := NewClient(context.Background(), Config{
		URL:                os.Getenv("OMADA_URL"),
		Username:           os.Getenv("OMADA_USERNAME"),
		Password:           os.Getenv("OMADA_PASSWORD"),
		Site:               os.Getenv("OMADA_SITE"),
		InsecureSkipVerify: true,
	})
	if err != nil {
		t.Fatalf("connect to the test controller: %v", err)
	}
	return client
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func cleanUp(t *testing.T, remove func() error) {
	t.Helper()
	t.Cleanup(func() {
		if err := remove(); err != nil {
			t.Errorf("clean up: %v", err)
		}
	})
}

func TestIntegrationNetworkAndPortProfile(t *testing.T) {
	client := newIntegrationClient(t)
	ctx := context.Background()

	networkID, err := client.CreateNetwork(ctx, Network{Name: integrationPrefix + "vlan", Purpose: "vlan", VLAN: 2999})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteNetwork(ctx, networkID) })

	requireNoError(t, client.UpdateNetwork(ctx, networkID, Network{Name: integrationPrefix + "vlan-renamed", Purpose: "vlan", VLAN: 2998}))
	network, err := client.GetNetwork(ctx, networkID)
	requireNoError(t, err)
	if network.Name != integrationPrefix+"vlan-renamed" || network.VLAN != 2998 {
		t.Errorf("network = %+v, want the renamed network on VLAN 2998", network)
	}

	profileID, err := client.CreatePortProfile(ctx, PortProfile{
		Name: integrationPrefix + "profile", PoE: 2, NativeNetworkID: networkID, TaggedNetworkIDs: []string{}, UntaggedNetworkIDs: []string{networkID},
	})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeletePortProfile(ctx, profileID) })

	requireNoError(t, client.UpdatePortProfile(ctx, profileID, PortProfile{
		Name: integrationPrefix + "profile-renamed", PoE: 1, NativeNetworkID: networkID, TaggedNetworkIDs: []string{}, UntaggedNetworkIDs: []string{networkID},
	}))
	profile, err := client.GetPortProfile(ctx, profileID)
	requireNoError(t, err)
	if profile.Name != integrationPrefix+"profile-renamed" || profile.PoE != 1 {
		t.Errorf("profile = %+v, want the renamed profile with PoE 1", profile)
	}
}

func TestIntegrationDHCPReservationAndStaticRoute(t *testing.T) {
	client := newIntegrationClient(t)
	ctx := context.Background()
	networkID, err := client.FindNetworkID(ctx, defaultNetworkName)
	requireNoError(t, err)

	neighbour := DHCPReservation{MAC: "AA-BB-CC-DD-EE-98", IPAddress: "192.168.0.98", NetworkID: networkID, Description: "it-neighbour", Enabled: true}
	requireNoError(t, client.CreateDHCPReservation(ctx, neighbour))
	cleanUp(t, func() error { return client.DeleteDHCPReservation(ctx, neighbour.MAC) })

	reservation := DHCPReservation{MAC: "AA-BB-CC-DD-EE-99", IPAddress: "192.168.0.99", NetworkID: networkID, Description: "it", Enabled: true}
	requireNoError(t, client.CreateDHCPReservation(ctx, reservation))
	cleanUp(t, func() error { return client.DeleteDHCPReservation(ctx, reservation.MAC) })
	reservation.Description = "it-changed"
	requireNoError(t, client.UpdateDHCPReservation(ctx, reservation))
	readReservation, err := client.GetDHCPReservation(ctx, reservation.MAC)
	requireNoError(t, err)
	if readReservation.MAC != reservation.MAC || readReservation.Description != "it-changed" {
		t.Errorf("reservation = %+v, want the changed description", readReservation)
	}

	route := StaticRoute{Name: integrationPrefix + "route", Enabled: true, Destinations: []string{"10.99.0.0/24"}, NextHop: defaultNetworkRoute, Metric: 5}
	routeID, err := client.CreateStaticRoute(ctx, route)
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteStaticRoute(ctx, routeID) })
	route.Metric = 7
	requireNoError(t, client.UpdateStaticRoute(ctx, routeID, route))
	readRoute, err := client.GetStaticRoute(ctx, routeID)
	requireNoError(t, err)
	if readRoute.Metric != 7 {
		t.Errorf("route = %+v, want metric 7", readRoute)
	}
}

func TestIntegrationIPGroupAndACLs(t *testing.T) {
	client := newIntegrationClient(t)
	ctx := context.Background()
	networkID, err := client.FindNetworkID(ctx, defaultNetworkName)
	requireNoError(t, err)

	groupID, err := client.CreateIPGroup(ctx, IPGroup{Name: integrationPrefix + "group", Type: IPGroupType, IPList: []IPRange{{IP: "192.168.50.0", Mask: 24}}})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteIPGroup(ctx, IPGroupType, groupID) })
	requireNoError(t, client.UpdateIPGroup(ctx, groupID, IPGroup{Name: integrationPrefix + "group", Type: IPGroupType, IPList: []IPRange{{IP: "192.168.51.0", Mask: 24}}}))
	group, err := client.GetIPGroup(ctx, groupID)
	requireNoError(t, err)
	if len(group.IPList) != 1 || group.IPList[0].IP != "192.168.51.0" {
		t.Errorf("group = %+v, want the changed address", group)
	}

	for _, aclType := range []int64{GatewayACLType, SwitchACLType} {
		destinationType, destinationID := int64(NetworkEndpointType), networkID
		if aclType == GatewayACLType {
			destinationType, destinationID = IPGroupEndpointType, groupID
		}
		acl := FirewallACL{
			Name: integrationPrefix + "acl", Type: aclType, Policy: 1, Protocols: []int64{256},
			SourceType: NetworkEndpointType, SourceIDs: []string{networkID}, DestinationType: destinationType, DestinationIDs: []string{destinationID},
		}
		aclID, err := client.CreateFirewallACL(ctx, acl)
		requireNoError(t, err)
		cleanUp(t, func() error { return client.DeleteFirewallACL(ctx, aclID) })

		acl.Enabled = true
		requireNoError(t, client.UpdateFirewallACL(ctx, aclID, acl))
		read, err := client.GetFirewallACL(ctx, aclType, aclID)
		requireNoError(t, err)
		if !read.Enabled || read.Type != aclType {
			t.Errorf("acl type %d = %+v, want it enabled with its type", aclType, read)
		}
	}
}

func TestIntegrationWiFi(t *testing.T) {
	client := newIntegrationClient(t)
	ctx := context.Background()

	groupID, err := client.CreateWLANGroup(ctx, WLANGroup{Name: integrationPrefix + "group"})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteWLANGroup(ctx, groupID) })
	requireNoError(t, client.UpdateWLANGroup(ctx, groupID, WLANGroup{Name: integrationPrefix + "group-renamed"}))

	radiusID, err := client.CreateRadiusProfile(ctx, RadiusProfile{
		Name: integrationPrefix + "radius", AuthenticationHost: RadiusServer{Host: "192.168.0.10", Port: 1812, Secret: "secret"},
	})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteRadiusProfile(ctx, radiusID) })
	requireNoError(t, client.UpdateRadiusProfile(ctx, radiusID, RadiusProfile{
		Name: integrationPrefix + "radius", AuthenticationHost: RadiusServer{Host: "192.168.0.11", Port: 1812, Secret: "secret"},
	}))
	radius, err := client.GetRadiusProfile(ctx, radiusID)
	requireNoError(t, err)
	if radius.AuthenticationHost.Host != "192.168.0.11" {
		t.Errorf("radius = %+v, want the changed host", radius)
	}

	limitID, err := client.CreateRateLimitProfile(ctx, RateLimitProfile{Name: integrationPrefix + "limit", DownLimitEnabled: true, DownLimit: 2048})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteRateLimitProfile(ctx, limitID) })

	ssidID, err := client.CreateSSID(ctx, groupID, SSID{
		Name: integrationPrefix + "ssid", Band: Band24GHz | Band5GHz, Security: PersonalSecurity, IsBroadcast: true, PMFMode: PMFDisabled,
		Personal: NewPersonalSettings("passphrase123"), ClientLimit: RateLimitReference{ProfileID: limitID},
	})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteSSID(ctx, groupID, ssidID) })

	requireNoError(t, client.UpdateSSID(ctx, groupID, ssidID, SSID{
		Name: integrationPrefix + "ssid", Band: Band5GHz, Security: EnterpriseSecurity, PMFMode: PMFRequired,
		Enterprise: NewEnterpriseSetting(radiusID),
		VLAN:       VLANSettings{Mode: CustomVLANMode, CustomConfig: &CustomVLANConfig{Source: VLANIDSource, VLANID: 420}},
	}))
	enterprise, err := client.GetSSID(ctx, groupID, ssidID)
	requireNoError(t, err)
	if enterprise.Security != EnterpriseSecurity || enterprise.Personal != nil || enterprise.Enterprise.RadiusProfileID != radiusID || enterprise.IsBroadcast {
		t.Errorf("ssid = %+v, want a hidden enterprise SSID without personal settings", enterprise)
	}

	requireNoError(t, client.UpdateSSID(ctx, groupID, ssidID, SSID{Name: integrationPrefix + "ssid", Band: Band24GHz, Security: OpenSecurity, IsBroadcast: true}))
	open, err := client.GetSSID(ctx, groupID, ssidID)
	requireNoError(t, err)
	if open.Security != OpenSecurity || open.Enterprise != nil {
		t.Errorf("ssid = %+v, want an open SSID", open)
	}
}

func TestIntegrationLookupsFindObjectsByName(t *testing.T) {
	client := newIntegrationClient(t)
	ctx := context.Background()

	if _, err := client.FindNetworkID(ctx, defaultNetworkName); err != nil {
		t.Errorf("find the default network: %v", err)
	}
	if _, err := client.FindWLANGroupID(ctx, "Default"); err != nil {
		t.Errorf("find the default WLAN group: %v", err)
	}
	if _, err := client.FindNetworkID(ctx, "no-such-network"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want not found for a network that does not exist", err)
	}
}

func TestIntegrationClientLogsInAgainAfterTheSessionEnds(t *testing.T) {
	client := newIntegrationClient(t)
	ctx := context.Background()
	requireNoError(t, client.send(ctx, http.MethodPost, client.apiURL("logout"), nil, nil))

	_, err := client.FindNetworkID(ctx, defaultNetworkName)

	if err != nil {
		t.Errorf("find the default network after the session ended: %v", err)
	}
}

func TestIntegrationTimeRange(t *testing.T) {
	client := newIntegrationClient(t)
	ctx := context.Background()

	id, err := client.CreateTimeRange(ctx, TimeRange{Name: integrationPrefix + "hours", Periods: []TimePeriod{{Day: 1, StartMinute: 8 * 60, EndMinute: 18*60 + 30}}})
	requireNoError(t, err)
	cleanUp(t, func() error { return client.DeleteTimeRange(ctx, id) })

	requireNoError(t, client.UpdateTimeRange(ctx, id, TimeRange{
		Name:    integrationPrefix + "hours",
		Periods: []TimePeriod{{Day: 6, StartMinute: 9*60 + 15, EndMinute: 17 * 60}, {Day: 7, StartMinute: 9*60 + 15, EndMinute: 17 * 60}},
	}))
	timeRange, err := client.GetTimeRange(ctx, id)
	requireNoError(t, err)
	if len(timeRange.Periods) != 2 || timeRange.Periods[0].Day != 6 || timeRange.Periods[0].StartMinute != 9*60+15 {
		t.Errorf("time range = %+v, want the two weekend periods from 09:15 to 17:00", timeRange)
	}

	everyDayBody := timeRangeBody(TimeRange{Name: integrationPrefix + "every-day"})
	everyDayBody["dayMode"] = 0
	everyDayBody["timeList"] = []timeEntry{{DayType: 0, StartHour: 8, EndHour: 9}}
	var created createdTimeRange
	requireNoError(t, client.send(ctx, http.MethodPost, client.siteURL(timeRangesPath), everyDayBody, &created))
	cleanUp(t, func() error { return client.DeleteTimeRange(ctx, created.ID) })
	everyDay, err := client.GetTimeRange(ctx, created.ID)
	requireNoError(t, err)
	if len(everyDay.Periods) != 7 {
		t.Errorf("every-day range = %+v, want one period for each of the 7 days", everyDay.Periods)
	}
}
