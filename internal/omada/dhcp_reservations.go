package omada

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

const dhcpReservationsPath = "setting/service/dhcp"

// DHCPReservation is addressed by MAC address; the controller has no endpoint that takes its id.
type DHCPReservation struct {
	MAC         string `json:"mac"`
	IPAddress   string `json:"ip"`
	NetworkID   string `json:"netId"`
	Description string `json:"description"`
	Enabled     bool   `json:"status"`
}

func (client *Client) CreateDHCPReservation(ctx context.Context, reservation DHCPReservation) error {
	err := client.send(ctx, http.MethodPost, client.siteURL(dhcpReservationsPath), reservation, nil)
	if err != nil {
		return fmt.Errorf("create DHCP reservation %s: %w", reservation.MAC, err)
	}
	return nil
}

func (client *Client) GetDHCPReservation(ctx context.Context, mac string) (DHCPReservation, error) {
	var reservation DHCPReservation
	current, err := client.findObject(ctx, client.dhcpReservationSearchURL(mac), "mac", mac)
	if err != nil {
		return reservation, fmt.Errorf("read DHCP reservation: %w", err)
	}
	return reservation, decodeObject(current, &reservation)
}

// Searching for the MAC keeps the controller from returning, and this client from paging through, every reservation.
func (client *Client) dhcpReservationSearchURL(mac string) string {
	return client.siteURL(dhcpReservationsPath) + "?searchKey=" + url.QueryEscape(mac)
}

func (client *Client) UpdateDHCPReservation(ctx context.Context, reservation DHCPReservation) error {
	endpoint := client.siteURL(dhcpReservationsPath + "/" + reservation.MAC)
	if err := client.send(ctx, http.MethodPut, endpoint, reservation, nil); err != nil {
		return fmt.Errorf("update DHCP reservation %s: %w", reservation.MAC, err)
	}
	return nil
}

func (client *Client) DeleteDHCPReservation(ctx context.Context, mac string) error {
	if err := client.deleteObject(ctx, client.siteURL(dhcpReservationsPath+"/"+mac)); err != nil {
		return fmt.Errorf("delete DHCP reservation %s: %w", mac, err)
	}
	return nil
}
