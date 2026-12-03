package omada

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const (
	testOmadacID = "controller1"
	testSiteID   = "site1"
	testToken    = "csrf-token"
)

type recordedRequest struct {
	Method string
	Path   string
	Body   string
	Token  string
}

// fakeController answers like an Omada controller: HTTP 200 with an errorCode envelope.
type fakeController struct {
	t                *testing.T
	requests         []recordedRequest
	handlers         map[string]func(request *http.Request) (result any, errorCode int)
	isSessionExpired atomic.Bool
	loginCount       atomic.Int64
	requestsLock     sync.Mutex
}

func newFakeController(t *testing.T) (*fakeController, *Client) {
	t.Helper()
	controller := &fakeController{t: t, handlers: map[string]func(*http.Request) (any, int){}}
	controller.handlers["GET /api/info"] = func(*http.Request) (any, int) {
		return map[string]string{"omadacId": testOmadacID}, 0
	}
	controller.handlers["POST /"+testOmadacID+"/api/v2/login"] = func(*http.Request) (any, int) {
		controller.isSessionExpired.Store(false)
		return map[string]string{"token": controller.nextToken()}, 0
	}
	controller.handlers["GET /"+testOmadacID+"/api/v2/sites"] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 1, "data": []map[string]string{{"id": testSiteID, "name": "Home"}}}, 0
	}

	server := httptest.NewTLSServer(http.HandlerFunc(controller.serve))
	t.Cleanup(server.Close)

	client, err := NewClient(context.Background(), Config{
		URL: server.URL, Username: "admin", Password: "secret", Site: "Home", InsecureSkipVerify: true,
	})
	if err != nil {
		t.Fatalf("create client: %v", err)
	}
	return controller, client
}

func (controller *fakeController) serve(writer http.ResponseWriter, request *http.Request) {
	body, _ := io.ReadAll(request.Body)
	controller.requestsLock.Lock()
	controller.requests = append(controller.requests, recordedRequest{
		Method: request.Method, Path: request.URL.Path, Body: string(body), Token: request.Header.Get("Csrf-Token"),
	})
	controller.requestsLock.Unlock()

	if controller.isSessionExpired.Load() && !strings.HasSuffix(request.URL.Path, "/login") {
		http.Redirect(writer, request, "/login", http.StatusFound)
		return
	}

	handler, isKnown := controller.handlers[request.Method+" "+request.URL.Path]
	if !isKnown {
		controller.t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
		handler = func(*http.Request) (any, int) { return nil, -1600 }
	}
	result, errorCode := handler(request)
	json.NewEncoder(writer).Encode(map[string]any{"errorCode": errorCode, "msg": "message", "result": result})
}

func (controller *fakeController) lastRequest() recordedRequest {
	return controller.requests[len(controller.requests)-1]
}

func sitePath(path string) string {
	return fmt.Sprintf("/%s/api/v2/sites/%s/%s", testOmadacID, testSiteID, path)
}

func TestNewClientSendsTheCsrfTokenAfterLogin(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(networksPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 0, "data": []any{}}, 0
	}

	_, err := listAll[Network](context.Background(), client, client.siteURL(networksPath))

	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if controller.lastRequest().Token != testToken {
		t.Errorf("csrf token = %q, want %q", controller.lastRequest().Token, testToken)
	}
}

func TestNewClientFailsWhenTheSiteDoesNotExist(t *testing.T) {
	controller, _ := newFakeController(t)
	server := httptest.NewTLSServer(http.HandlerFunc(controller.serve))
	defer server.Close()

	_, err := NewClient(context.Background(), Config{URL: server.URL, Site: "Missing", InsecureSkipVerify: true})

	if err == nil || !strings.Contains(err.Error(), `site "Missing"`) {
		t.Fatalf("error = %v, want a missing site error", err)
	}
}

func TestSendTurnsANonZeroErrorCodeIntoAnError(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["DELETE "+sitePath(networksPath+"/n1")] = func(*http.Request) (any, int) { return nil, -33515 }

	err := client.DeleteNetwork(context.Background(), "n1")

	var apiError *APIError
	if !errors.As(err, &apiError) || apiError.Code != -33515 {
		t.Fatalf("error = %v, want an APIError with code -33515", err)
	}
}

func TestListAllReadsEveryPage(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(dhcpReservationsPath)] = func(request *http.Request) (any, int) {
		if request.URL.Query().Get("currentPage") == "1" {
			return map[string]any{"totalRows": 3, "data": []DHCPReservation{{MAC: "A"}, {MAC: "B"}}}, 0
		}
		return map[string]any{"totalRows": 3, "data": []DHCPReservation{{MAC: "C"}}}, 0
	}

	reservations, err := listAll[DHCPReservation](context.Background(), client, client.siteURL(dhcpReservationsPath))

	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(reservations) != 3 {
		t.Errorf("got %d reservations, want 3", len(reservations))
	}
}

func TestGetNetworkReturnsNotFoundForAnUnknownId(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(networksPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 0, "data": []any{}}, 0
	}

	_, err := client.GetNetwork(context.Background(), "missing")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateNetworkKeepsSettingsTheProviderDoesNotManage(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(networksPath)] = func(*http.Request) (any, int) {
		existing := map[string]any{
			"id": "n1", "name": "Old", "vlan": 5, "portal": true,
			"dhcpSettings": map[string]any{"enable": true, "leasetime": 120, "ipRangeStart": 3232235520},
		}
		return map[string]any{"totalRows": 1, "data": []any{existing}}, 0
	}
	controller.handlers["PATCH "+sitePath(networksPath+"/n1")] = func(*http.Request) (any, int) { return nil, 0 }
	changed := Network{Name: "New", Purpose: "vlan", VLAN: 6, DHCP: &DHCPSettings{Enabled: true, LeaseMinutes: 60}}

	err := client.UpdateNetwork(context.Background(), "n1", changed)

	if err != nil {
		t.Fatalf("update: %v", err)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(controller.lastRequest().Body), &sent); err != nil {
		t.Fatalf("decode sent body: %v", err)
	}
	dhcp := sent["dhcpSettings"].(map[string]any)
	if sent["name"] != "New" || sent["portal"] != true || dhcp["leasetime"] != float64(60) || dhcp["ipRangeStart"] != float64(3232235520) {
		t.Errorf("sent body = %v, want the changes merged into the existing record", sent)
	}
}

func TestCreateStaticRouteFindsTheIdByName(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+sitePath(staticRoutesPath)] = func(*http.Request) (any, int) { return nil, 0 }
	controller.handlers["GET "+sitePath(staticRoutesPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 1, "data": []StaticRoute{{ID: "r1", Name: "uplink"}}}, 0
	}

	id, err := client.CreateStaticRoute(context.Background(), StaticRoute{Name: "uplink"})

	if err != nil || id != "r1" {
		t.Fatalf("id = %q, err = %v, want r1", id, err)
	}
}

func TestListAllKeepsQueryParametersOfTheEndpoint(t *testing.T) {
	controller, client := newFakeController(t)
	var gotType string
	controller.handlers["GET "+sitePath(firewallACLsPath)] = func(request *http.Request) (any, int) {
		gotType = request.URL.Query().Get("type")
		return map[string]any{"totalRows": 0, "data": []any{}}, 0
	}

	_, err := client.GetFirewallACL(context.Background(), GatewayACLType, "missing")

	if !errors.Is(err, ErrNotFound) || gotType != "0" {
		t.Fatalf("err = %v, type = %q, want not found with type=0", err, gotType)
	}
}

func TestUpdateIPGroupAddressesTheGroupByTypeAndId(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(groupsPath)] = func(*http.Request) (any, int) {
		return map[string]any{"data": []any{map[string]any{"groupId": "g1", "name": "old", "type": 1}}}, 0
	}
	controller.handlers["PATCH "+sitePath(groupsPath+"/1/g1")] = func(*http.Request) (any, int) { return nil, 0 }

	err := client.UpdateIPGroup(context.Background(), "g1", IPGroup{Name: "new", Type: IPPortGroupType})

	if err != nil {
		t.Fatalf("update: %v", err)
	}
}

func TestDeleteIPGroupAddressesTheGroupByTypeAndId(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["DELETE "+sitePath(groupsPath+"/0/g1")] = func(*http.Request) (any, int) { return nil, 0 }

	err := client.DeleteIPGroup(context.Background(), IPGroupType, "g1")

	if err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestCreatePortForwardFindsTheIdByName(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+sitePath(portForwardsPath)] = func(*http.Request) (any, int) { return nil, 0 }
	controller.handlers["GET "+sitePath(portForwardsPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 1, "data": []PortForward{{ID: "f1", Name: "HTTP"}}}, 0
	}

	id, err := client.CreatePortForward(context.Background(), PortForward{Name: "HTTP"})

	if err != nil || id != "f1" {
		t.Fatalf("id = %q, err = %v, want f1", id, err)
	}
}

func TestCreateRateLimitProfileReturnsTheIdFromTheResponse(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+sitePath(rateLimitProfilesPath)] = func(*http.Request) (any, int) {
		return map[string]string{"id": "r1"}, 0
	}

	id, err := client.CreateRateLimitProfile(context.Background(), RateLimitProfile{Name: "guests"})

	if err != nil || id != "r1" {
		t.Fatalf("id = %q, err = %v, want r1", id, err)
	}
}

func TestListAllAcceptsABareArray(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(rateLimitProfilesPath)] = func(*http.Request) (any, int) {
		return []RateLimitProfile{{ID: "r1", Name: "Default"}, {ID: "r2", Name: "guests"}}, 0
	}

	profile, err := client.GetRateLimitProfile(context.Background(), "r2")

	if err != nil || profile.Name != "guests" {
		t.Fatalf("profile = %+v, err = %v, want guests", profile, err)
	}
}

func TestGetFirewallACLListsRulesOfTheRequestedType(t *testing.T) {
	controller, client := newFakeController(t)
	var gotType string
	controller.handlers["GET "+sitePath(firewallACLsPath)] = func(request *http.Request) (any, int) {
		gotType = request.URL.Query().Get("type")
		return map[string]any{"totalRows": 1, "data": []FirewallACL{{ID: "a1", Name: "AZ1 to AZ2"}}}, 0
	}

	acl, err := client.GetFirewallACL(context.Background(), SwitchACLType, "a1")

	if err != nil || acl.Name != "AZ1 to AZ2" || gotType != "1" {
		t.Fatalf("acl = %+v, err = %v, type = %q, want the switch rule with type=1", acl, err, gotType)
	}
}

func TestCreateSSIDSendsTheSwitchesTheControllerRequires(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+sitePath("setting/wlans/g1/ssids")] = func(*http.Request) (any, int) {
		return map[string]string{"ssidId": "s1"}, 0
	}

	id, err := client.CreateSSID(context.Background(), "g1", SSID{Name: "home", Band: 3, Security: PersonalSecurity})

	sentBody := controller.lastRequest().Body
	hasSwitches := strings.Contains(sentBody, `"macFilterEnable":false`) && strings.Contains(sentBody, `"wlanScheduleEnable":false`) &&
		strings.Contains(sentBody, `"guestNetEnable":false`)
	if err != nil || id != "s1" || !hasSwitches {
		t.Fatalf("id = %q, err = %v, body = %s, want s1 with the required switches", id, err, sentBody)
	}
}

func TestUpdateSSIDDropsPassphraseSettingsWhenTheSSIDBecomesOpen(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath("setting/wlans/g1/ssids")] = func(*http.Request) (any, int) {
		existing := map[string]any{"id": "s1", "name": "home", "pskSetting": map[string]any{"securityKey": "old"}, "pmfMode": 3}
		return map[string]any{"totalRows": 1, "data": []any{existing}}, 0
	}
	controller.handlers["PATCH "+sitePath("setting/wlans/g1/ssids/s1")] = func(*http.Request) (any, int) {
		return nil, 0
	}

	err := client.UpdateSSID(context.Background(), "g1", "s1", SSID{Name: "home", Security: OpenSecurity})

	sentBody := controller.lastRequest().Body
	if err != nil || strings.Contains(sentBody, "pskSetting") {
		t.Fatalf("err = %v, body = %s, want no pskSetting", err, sentBody)
	}
}

func TestUpdateRadiusProfileSendsRadSecSettingsAndKeepsOtherServerSettings(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(radiusProfilesPath)] = func(*http.Request) (any, int) {
		server := map[string]any{"radiusServerIp": "1.1.1.1", "radiusPort": 1812, "radSecEnable": false, "unmanaged": "kept"}
		return []any{map[string]any{"radiusProfileId": "r1", "name": "old", "authServer": []any{server}}}, 0
	}
	controller.handlers["PATCH "+sitePath(radiusProfilesPath+"/r1")] = func(*http.Request) (any, int) {
		return nil, 0
	}

	err := client.UpdateRadiusProfile(context.Background(), "r1", RadiusProfile{
		Name: "new", AuthenticationHost: RadiusServer{
			Host: "2.2.2.2", Port: 2083, Secret: "s", RadSecEnabled: true, CACertificateID: "ca1", ClientCertificateID: "client1",
		},
	})

	sentBody := controller.lastRequest().Body
	sendsRadSec := strings.Contains(sentBody, `"radSecEnable":true`) &&
		strings.Contains(sentBody, `"caCert":"ca1"`) && strings.Contains(sentBody, `"clientCert":"client1"`)
	if err != nil || !sendsRadSec || !strings.Contains(sentBody, `"unmanaged":"kept"`) {
		t.Fatalf("err = %v, body = %s, want the RadSec settings sent and the unmanaged setting kept", err, sentBody)
	}
}

func TestCreateRadiusProfileSendsTheAuthenticationServer(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+sitePath(radiusProfilesPath)] = func(*http.Request) (any, int) {
		return map[string]string{"id": "r1"}, 0
	}

	id, err := client.CreateRadiusProfile(context.Background(), RadiusProfile{
		Name: "office", AuthenticationHost: RadiusServer{Host: "10.0.0.5", Port: 1812, Secret: "s"},
	})

	sentBody := controller.lastRequest().Body
	if err != nil || id != "r1" || !strings.Contains(sentBody, `"radiusServerIp":"10.0.0.5"`) {
		t.Fatalf("id = %q, err = %v, body = %s, want r1 with the server", id, err, sentBody)
	}
}

func TestCreateFirewallACLBindsASwitchRuleToAllSwitches(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+sitePath(firewallACLsPath)] = func(*http.Request) (any, int) { return nil, 0 }
	controller.handlers["GET "+sitePath(firewallACLsPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 1, "data": []FirewallACL{{ID: "a1", Name: "AZ"}}}, 0
	}

	_, err := client.CreateFirewallACL(context.Background(), FirewallACL{Name: "AZ", Type: SwitchACLType})

	var postBody string
	for _, request := range controller.requests {
		if request.Method == "POST" && strings.HasSuffix(request.Path, firewallACLsPath) {
			postBody = request.Body
		}
	}
	if err != nil || !strings.Contains(postBody, `"bindingType":0`) {
		t.Fatalf("err = %v, body = %s, want bindingType 0", err, postBody)
	}
}

func TestFindNetworkIDReturnsTheIdOfTheNamedNetwork(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(networksPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 2, "data": []Network{{ID: "n1", Name: "Default"}, {ID: "n2", Name: "IOT"}}}, 0
	}

	id, err := client.FindNetworkID(context.Background(), "IOT")

	if err != nil || id != "n2" {
		t.Fatalf("id = %q, err = %v, want n2", id, err)
	}
}

func TestFindNetworkIDReturnsNotFoundForAnUnknownName(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(networksPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 0, "data": []Network{}}, 0
	}

	_, err := client.FindNetworkID(context.Background(), "missing")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestFindRadiusProfileIDReadsTheBareArrayWithItsOwnIdKey(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(radiusProfilesPath)] = func(*http.Request) (any, int) {
		return []any{map[string]any{"radiusProfileId": "r1", "name": "office"}}, 0
	}

	id, err := client.FindRadiusProfileID(context.Background(), "office")

	if err != nil || id != "r1" {
		t.Fatalf("id = %q, err = %v, want r1", id, err)
	}
}

func TestFindIPGroupIDIgnoresGroupsOfOtherKinds(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(groupsPath)] = func(*http.Request) (any, int) {
		const macGroupType = 2
		return map[string]any{"totalRows": 2, "data": []IPGroup{{ID: "mac", Name: "office", Type: macGroupType}, {ID: "ip", Name: "office", Type: IPGroupType}}}, 0
	}

	id, err := client.FindIPGroupID(context.Background(), "office")

	if err != nil || id != "ip" {
		t.Fatalf("id = %q, err = %v, want the IP group", id, err)
	}
}

func TestUpdateNetworkDropsAnEmptyDHCPGuard(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(networksPath)] = func(*http.Request) (any, int) {
		existing := map[string]any{"id": "n1", "name": "Old", "dhcpGuard": map[string]any{}}
		return map[string]any{"totalRows": 1, "data": []any{existing}}, 0
	}
	controller.handlers["PATCH "+sitePath(networksPath+"/n1")] = func(*http.Request) (any, int) { return nil, 0 }

	err := client.UpdateNetwork(context.Background(), "n1", Network{Name: "New", Purpose: "vlan", VLAN: 5})

	sentBody := controller.lastRequest().Body
	if err != nil || strings.Contains(sentBody, "dhcpGuard") {
		t.Fatalf("err = %v, body = %s, want no dhcpGuard", err, sentBody)
	}
}

// The first login gets testToken. Later ones get a new token, like a real controller issues.
func (controller *fakeController) nextToken() string {
	loginNumber := controller.loginCount.Add(1)
	if loginNumber == 1 {
		return testToken
	}
	return fmt.Sprintf("%s-%d", testToken, loginNumber)
}

func (controller *fakeController) countRequests(method string, pathSuffix string) int {
	controller.requestsLock.Lock()
	defer controller.requestsLock.Unlock()
	count := 0
	for _, request := range controller.requests {
		if request.Method == method && strings.HasSuffix(request.Path, pathSuffix) {
			count++
		}
	}
	return count
}

func TestRequestAfterTheSessionExpiredLogsInAgainAndSucceeds(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(networksPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 1, "data": []Network{{ID: "n1", Name: "Default"}}}, 0
	}
	controller.isSessionExpired.Store(true)

	network, err := client.GetNetwork(context.Background(), "n1")

	if err != nil || network.Name != "Default" || controller.countRequests("POST", "/login") != 2 {
		t.Fatalf("network = %+v, err = %v, logins = %d, want the network after exactly one new login",
			network, err, controller.countRequests("POST", "/login"))
	}
}

func TestParallelRequestsAfterTheSessionExpiredShareOneNewLogin(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["GET "+sitePath(networksPath)] = func(*http.Request) (any, int) {
		return map[string]any{"totalRows": 1, "data": []Network{{ID: "n1", Name: "Default"}}}, 0
	}
	controller.isSessionExpired.Store(true)

	var waitForRequests sync.WaitGroup
	for range 8 {
		waitForRequests.Add(1)
		go func() {
			defer waitForRequests.Done()
			if _, err := client.GetNetwork(context.Background(), "n1"); err != nil {
				t.Errorf("read network: %v", err)
			}
		}()
	}
	waitForRequests.Wait()

	if logins := controller.countRequests("POST", "/login"); logins != 2 {
		t.Errorf("logins = %d, want 2: the first one and a single new one", logins)
	}
}

func TestGetDHCPReservationSearchesForTheMacInsteadOfListingEverything(t *testing.T) {
	controller, client := newFakeController(t)
	var searchKey string
	controller.handlers["GET "+sitePath(dhcpReservationsPath)] = func(request *http.Request) (any, int) {
		searchKey = request.URL.Query().Get("searchKey")
		return map[string]any{"totalRows": 1, "data": []DHCPReservation{{MAC: "AA-BB-CC-DD-EE-01", IPAddress: "192.168.0.5"}}}, 0
	}

	reservation, err := client.GetDHCPReservation(context.Background(), "AA-BB-CC-DD-EE-01")

	if err != nil || reservation.IPAddress != "192.168.0.5" || searchKey != "AA-BB-CC-DD-EE-01" {
		t.Fatalf("reservation = %+v, err = %v, searchKey = %q, want the reservation found by searching for its MAC", reservation, err, searchKey)
	}
}

func TestCreateTimeRangeReturnsTheProfileId(t *testing.T) {
	controller, client := newFakeController(t)
	controller.handlers["POST "+sitePath(timeRangesPath)] = func(*http.Request) (any, int) {
		return map[string]string{"profileId": "t1"}, 0
	}

	id, err := client.CreateTimeRange(context.Background(), TimeRange{Name: "office", Periods: []TimePeriod{{Day: 2, StartMinute: 60, EndMinute: 120}}})

	sentBody := controller.lastRequest().Body
	if err != nil || id != "t1" || !strings.Contains(sentBody, `"dayTue":true`) || !strings.Contains(sentBody, `"dayType":2`) {
		t.Fatalf("id = %q, err = %v, body = %s, want t1 with Tuesday active", id, err, sentBody)
	}
}

func fakeSSIDWithHotspotV2(controller *fakeController) {
	controller.handlers["GET "+sitePath("setting/wlans/g1/ssids")] = func(*http.Request) (any, int) {
		existing := map[string]any{
			"id": "s1", "name": "eduroam",
			"hotspotV2Setting": map[string]any{"hotspotV2Enable": true, "operatorDomain": "example.org", "plmnId": []any{"20404"}},
		}
		return map[string]any{"totalRows": 1, "data": []any{existing}}, 0
	}
	controller.handlers["PATCH "+sitePath("setting/wlans/g1/ssids/s1")] = func(*http.Request) (any, int) {
		return nil, 0
	}
}

func TestUpdateSSIDKeepsHotspotV2SettingsTheProviderDoesNotManage(t *testing.T) {
	controller, client := newFakeController(t)
	fakeSSIDWithHotspotV2(controller)
	settings := &HotspotV2Settings{IsEnabled: true, OperatorDomain: "example.net", Realms: []HotspotV2Realm{}}

	err := client.UpdateSSID(context.Background(), "g1", "s1", SSID{Name: "eduroam", HotspotV2: settings})

	sentBody := controller.lastRequest().Body
	if err != nil || !strings.Contains(sentBody, `"plmnId":["20404"]`) || !strings.Contains(sentBody, `"operatorDomain":"example.net"`) {
		t.Fatalf("err = %v, body = %s, want the new domain and the old PLMN id", err, sentBody)
	}
}

func TestUpdateSSIDWithoutHotspotV2SwitchesItOffAndKeepsItsSettings(t *testing.T) {
	controller, client := newFakeController(t)
	fakeSSIDWithHotspotV2(controller)

	err := client.UpdateSSID(context.Background(), "g1", "s1", SSID{Name: "eduroam"})

	sentBody := controller.lastRequest().Body
	if err != nil || !strings.Contains(sentBody, `"hotspotV2Enable":false`) || !strings.Contains(sentBody, `"operatorDomain":"example.org"`) {
		t.Fatalf("err = %v, body = %s, want Hotspot 2.0 off with the old domain", err, sentBody)
	}
}
