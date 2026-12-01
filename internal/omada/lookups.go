package omada

import (
	"context"
	"fmt"
)

func (client *Client) FindNetworkID(ctx context.Context, name string) (string, error) {
	return client.findIDByName(ctx, "network", networksPath, "id", name)
}

func (client *Client) FindPortProfileID(ctx context.Context, name string) (string, error) {
	return client.findIDByName(ctx, "port profile", portProfilesPath, "id", name)
}

func (client *Client) FindWLANGroupID(ctx context.Context, name string) (string, error) {
	return client.findIDByName(ctx, "WLAN group", wlanGroupsPath, "id", name)
}

func (client *Client) FindRateLimitProfileID(ctx context.Context, name string) (string, error) {
	return client.findIDByName(ctx, "rate limit profile", rateLimitProfilesPath, "id", name)
}

func (client *Client) FindRadiusProfileID(ctx context.Context, name string) (string, error) {
	return client.findIDByName(ctx, "RADIUS profile", radiusProfilesPath, "radiusProfileId", name)
}

// FindIPGroupID skips groups of other kinds, such as MAC and domain groups, that share the list with IP groups.
func (client *Client) FindIPGroupID(ctx context.Context, name string) (string, error) {
	groups, err := listAll[IPGroup](ctx, client, client.siteURL(groupsPath))
	if err != nil {
		return "", fmt.Errorf("find IP group %q: %w", name, err)
	}
	for _, group := range groups {
		isIPGroup := group.Type == IPGroupType || group.Type == IPPortGroupType
		if isIPGroup && group.Name == name {
			return group.ID, nil
		}
	}
	return "", fmt.Errorf("find IP group %q: %w", name, ErrNotFound)
}

func (client *Client) findIDByName(ctx context.Context, kind string, path string, idKey string, name string) (string, error) {
	found, err := client.findObject(ctx, client.siteURL(path), "name", name)
	if err != nil {
		return "", fmt.Errorf("find %s: %w", kind, err)
	}
	id, isText := found[idKey].(string)
	if !isText {
		return "", fmt.Errorf("find %s %q: the controller returned no %s", kind, name, idKey)
	}
	return id, nil
}
