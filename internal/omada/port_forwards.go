package omada

import (
	"context"
	"fmt"
	"net/http"
)

const (
	portForwardsPath = "setting/transmission/portForwardings"
	portForwardType  = 0

	AnyAddressSource      = 0
	LimitedAddressSource  = 1
	AllProtocolsForwarded = 0
	TCPForwarded          = 1
	UDPForwarded          = 2
)

type PortForward struct {
	ID               string   `json:"id,omitempty"`
	Name             string   `json:"name"`
	Enabled          bool     `json:"status"`
	Source           int64    `json:"from"`
	LimitedAddresses []string `json:"limitedAddresses"`
	ExternalPort     string   `json:"externalPort"`
	ForwardIP        string   `json:"forwardIp"`
	ForwardPort      string   `json:"forwardPort"`
	Protocol         int64    `json:"protocol"`
	WANPortIDs       []string `json:"interfaceWanPortId"`
}

// CreatePortForward returns the new id by looking the forward up by name, because the create call does not return one.
func (client *Client) CreatePortForward(ctx context.Context, forward PortForward) (string, error) {
	if err := client.send(ctx, http.MethodPost, client.siteURL(portForwardsPath), forward, nil); err != nil {
		return "", fmt.Errorf("create port forward %q: %w", forward.Name, err)
	}

	created, err := client.findObject(ctx, client.portForwardsURL(), "name", forward.Name)
	if err != nil {
		return "", fmt.Errorf("find created port forward: %w", err)
	}
	var createdForward PortForward
	if err := decodeObject(created, &createdForward); err != nil {
		return "", err
	}
	return createdForward.ID, nil
}

func (client *Client) GetPortForward(ctx context.Context, id string) (PortForward, error) {
	var forward PortForward
	current, err := client.findObject(ctx, client.portForwardsURL(), "id", id)
	if err != nil {
		return forward, fmt.Errorf("read port forward: %w", err)
	}
	return forward, decodeObject(current, &forward)
}

func (client *Client) UpdatePortForward(ctx context.Context, id string, forward PortForward) error {
	current, err := client.findObject(ctx, client.portForwardsURL(), "id", id)
	if err != nil {
		return fmt.Errorf("read port forward before update: %w", err)
	}
	body, err := overlay(current, forward)
	if err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPut, client.siteURL(portForwardsPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update port forward %q: %w", forward.Name, err)
	}
	return nil
}

func (client *Client) DeletePortForward(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(portForwardsPath+"/"+id)); err != nil {
		return fmt.Errorf("delete port forward: %w", err)
	}
	return nil
}

// The list call needs the forward type, unlike the calls that change a single forward.
func (client *Client) portForwardsURL() string {
	return fmt.Sprintf("%s?type=%d", client.siteURL(portForwardsPath), portForwardType)
}
