package omada

import (
	"context"
	"fmt"
	"net/http"
)

const wlanGroupsPath = "setting/wlans"

type WLANGroup struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

func (client *Client) CreateWLANGroup(ctx context.Context, group WLANGroup) (string, error) {
	var created createdObject
	body := object{"name": group.Name, "clone": false}
	if err := client.send(ctx, http.MethodPost, client.siteURL(wlanGroupsPath), body, &created); err != nil {
		return "", fmt.Errorf("create WLAN group %q: %w", group.Name, err)
	}
	return created.ID, nil
}

func (client *Client) GetWLANGroup(ctx context.Context, id string) (WLANGroup, error) {
	var group WLANGroup
	current, err := client.findObject(ctx, client.siteURL(wlanGroupsPath), "id", id)
	if err != nil {
		return group, fmt.Errorf("read WLAN group: %w", err)
	}
	return group, decodeObject(current, &group)
}

func (client *Client) UpdateWLANGroup(ctx context.Context, id string, group WLANGroup) error {
	current, err := client.findObject(ctx, client.siteURL(wlanGroupsPath), "id", id)
	if err != nil {
		return fmt.Errorf("read WLAN group before update: %w", err)
	}
	body, err := overlay(current, group)
	if err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPatch, client.siteURL(wlanGroupsPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update WLAN group %q: %w", group.Name, err)
	}
	return nil
}

func (client *Client) DeleteWLANGroup(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(wlanGroupsPath+"/"+id)); err != nil {
		return fmt.Errorf("delete WLAN group: %w", err)
	}
	return nil
}
