package omada

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

const (
	groupsPath = "setting/profiles/groups"

	IPGroupType     = 0
	IPPortGroupType = 1
)

type IPGroup struct {
	ID       string    `json:"groupId,omitempty"`
	Name     string    `json:"name"`
	Type     int64     `json:"type"`
	IPList   []IPRange `json:"ipList"`
	PortList []string  `json:"portList,omitempty"`
}

type IPRange struct {
	IP   string `json:"ip"`
	Mask int64  `json:"mask"`
}

func (client *Client) CreateIPGroup(ctx context.Context, group IPGroup) (string, error) {
	var id string
	if err := client.send(ctx, http.MethodPost, client.siteURL(groupsPath), group, &id); err != nil {
		return "", fmt.Errorf("create IP group %q: %w", group.Name, err)
	}
	return id, nil
}

func (client *Client) GetIPGroup(ctx context.Context, id string) (IPGroup, error) {
	var group IPGroup
	current, err := client.findObject(ctx, client.siteURL(groupsPath), "groupId", id)
	if err != nil {
		return group, fmt.Errorf("read IP group: %w", err)
	}
	return group, decodeObject(current, &group)
}

func (client *Client) UpdateIPGroup(ctx context.Context, id string, group IPGroup) error {
	current, err := client.findObject(ctx, client.siteURL(groupsPath), "groupId", id)
	if err != nil {
		return fmt.Errorf("read IP group before update: %w", err)
	}
	body, err := overlay(current, group)
	if err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPatch, client.siteURL(groupPath(group.Type, id)), body, nil); err != nil {
		return fmt.Errorf("update IP group %q: %w", group.Name, err)
	}
	return nil
}

func (client *Client) DeleteIPGroup(ctx context.Context, groupType int64, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(groupPath(groupType, id))); err != nil {
		return fmt.Errorf("delete IP group: %w", err)
	}
	return nil
}

// Updates and deletes address a group by its type as well as its id.
func groupPath(groupType int64, id string) string {
	return groupsPath + "/" + strconv.FormatInt(groupType, 10) + "/" + id
}
