package omada

import (
	"context"
	"fmt"
	"net/http"
)

const (
	firewallACLsPath   = "setting/firewall/acls"
	GatewayACLType     = 0
	SwitchACLType      = 1
	allSwitchesBinding = 0

	NetworkEndpointType = 0
	IPGroupEndpointType = 1
)

type FirewallACL struct {
	ID              string   `json:"id,omitempty"`
	Name            string   `json:"name"`
	Enabled         bool     `json:"status"`
	Type            int64    `json:"type"`
	Index           int64    `json:"index,omitempty"`
	Policy          int64    `json:"policy"`
	Protocols       []int64  `json:"protocols"`
	SourceType      int64    `json:"sourceType"`
	SourceIDs       []string `json:"sourceIds"`
	DestinationType int64    `json:"destinationType"`
	DestinationIDs  []string `json:"destinationIds"`
}

// CreateFirewallACL returns the new id by looking the rule up by name, because the create call does not return one.
func (client *Client) CreateFirewallACL(ctx context.Context, acl FirewallACL) (string, error) {
	body, err := overlay(newACLDefaults(acl.Type), acl)
	if err != nil {
		return "", err
	}
	if err := client.send(ctx, http.MethodPost, client.siteURL(firewallACLsPath), body, nil); err != nil {
		return "", fmt.Errorf("create firewall rule %q: %w", acl.Name, err)
	}

	created, err := client.findObject(ctx, client.firewallACLsURL(acl.Type), "name", acl.Name)
	if err != nil {
		return "", fmt.Errorf("find created firewall rule: %w", err)
	}
	var createdACL FirewallACL
	if err := decodeObject(created, &createdACL); err != nil {
		return "", err
	}
	return createdACL.ID, nil
}

// The controller refuses a switch rule that does not say which switches it applies to.
func newACLDefaults(aclType int64) object {
	if aclType == SwitchACLType {
		return object{"bindingType": allSwitchesBinding}
	}
	return object{}
}

func (client *Client) GetFirewallACL(ctx context.Context, aclType int64, id string) (FirewallACL, error) {
	var acl FirewallACL
	current, err := client.findObject(ctx, client.firewallACLsURL(aclType), "id", id)
	if err != nil {
		return acl, fmt.Errorf("read firewall rule: %w", err)
	}
	return acl, decodeObject(current, &acl)
}

func (client *Client) UpdateFirewallACL(ctx context.Context, id string, acl FirewallACL) error {
	current, err := client.findObject(ctx, client.firewallACLsURL(acl.Type), "id", id)
	if err != nil {
		return fmt.Errorf("read firewall rule before update: %w", err)
	}
	body, err := overlay(current, acl)
	if err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPut, client.siteURL(firewallACLsPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update firewall rule %q: %w", acl.Name, err)
	}
	return nil
}

func (client *Client) DeleteFirewallACL(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(firewallACLsPath+"/"+id)); err != nil {
		return fmt.Errorf("delete firewall rule: %w", err)
	}
	return nil
}

// The list call needs the rule type, unlike the calls that change a single rule.
func (client *Client) firewallACLsURL(aclType int64) string {
	return fmt.Sprintf("%s?type=%d", client.siteURL(firewallACLsPath), aclType)
}
