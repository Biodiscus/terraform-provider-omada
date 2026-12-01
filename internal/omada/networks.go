package omada

import (
	"context"
	"fmt"
	"net/http"
)

const (
	networksPath = "setting/lan/networks"

	DNSModeAutomatic = "auto"
	DNSModeManual    = "manual"
)

type Network struct {
	ID            string        `json:"id,omitempty"`
	Name          string        `json:"name"`
	Purpose       string        `json:"purpose"`
	VLAN          int64         `json:"vlan"`
	GatewaySubnet string        `json:"gatewaySubnet,omitempty"`
	InterfaceIDs  []string      `json:"interfaceIds,omitempty"`
	IGMPSnooping  bool          `json:"igmpSnoopEnable"`
	DHCP          *DHCPSettings `json:"dhcpSettings,omitempty"`
}

type DHCPSettings struct {
	Enabled      bool          `json:"enable"`
	RangeStart   string        `json:"ipaddrStart,omitempty"`
	RangeEnd     string        `json:"ipaddrEnd,omitempty"`
	RangePool    []AddressPool `json:"ipRangePool,omitempty"`
	DNSMode      string        `json:"dhcpns,omitempty"`
	PrimaryDNS   string        `json:"priDns,omitempty"`
	SecondaryDNS string        `json:"sndDns,omitempty"`
	LeaseMinutes int64         `json:"leasetime,omitempty"`
}

type AddressPool struct {
	Start string `json:"ipaddrStart"`
	End   string `json:"ipaddrEnd"`
}

func (client *Client) CreateNetwork(ctx context.Context, network Network) (string, error) {
	var id string
	err := client.send(ctx, http.MethodPost, client.siteURL(networksPath), network, &id)
	if err != nil {
		return "", fmt.Errorf("create network %q: %w", network.Name, err)
	}
	return id, nil
}

func (client *Client) GetNetwork(ctx context.Context, id string) (Network, error) {
	var network Network
	current, err := client.findObject(ctx, client.siteURL(networksPath), "id", id)
	if err != nil {
		return network, fmt.Errorf("read network: %w", err)
	}
	return network, decodeObject(current, &network)
}

func (client *Client) UpdateNetwork(ctx context.Context, id string, network Network) error {
	current, err := client.findObject(ctx, client.siteURL(networksPath), "id", id)
	if err != nil {
		return fmt.Errorf("read network before update: %w", err)
	}
	body, err := overlay(current, network)
	if err != nil {
		return err
	}
	dropEmptyDHCPGuard(body)
	if err := client.send(ctx, http.MethodPatch, client.siteURL(networksPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update network %q: %w", network.Name, err)
	}
	return nil
}

// A network without DHCP guard is read as an empty object, which the controller then refuses on update.
func dropEmptyDHCPGuard(body object) {
	guard, isObject := body["dhcpGuard"].(map[string]any)
	if isObject && len(guard) == 0 {
		delete(body, "dhcpGuard")
	}
}

func (client *Client) DeleteNetwork(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(networksPath+"/"+id)); err != nil {
		return fmt.Errorf("delete network: %w", err)
	}
	return nil
}
