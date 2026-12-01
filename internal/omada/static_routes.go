package omada

import (
	"context"
	"fmt"
	"net/http"
)

const (
	staticRoutesPath = "setting/transmission/staticRoutings"
	nextHopRouteType = 0
)

type StaticRoute struct {
	ID           string   `json:"id,omitempty"`
	Name         string   `json:"name"`
	Enabled      bool     `json:"status"`
	RouteType    int64    `json:"routeType"`
	Destinations []string `json:"destinations"`
	NextHop      string   `json:"nextHopIp"`
	Metric       int64    `json:"metric"`
}

// CreateStaticRoute returns the new id by looking the route up by name, because the create call does not return one.
func (client *Client) CreateStaticRoute(ctx context.Context, route StaticRoute) (string, error) {
	route.RouteType = nextHopRouteType
	err := client.send(ctx, http.MethodPost, client.siteURL(staticRoutesPath), route, nil)
	if err != nil {
		return "", fmt.Errorf("create static route %q: %w", route.Name, err)
	}

	created, err := client.findObject(ctx, client.siteURL(staticRoutesPath), "name", route.Name)
	if err != nil {
		return "", fmt.Errorf("find created static route: %w", err)
	}
	var createdRoute StaticRoute
	if err := decodeObject(created, &createdRoute); err != nil {
		return "", err
	}
	return createdRoute.ID, nil
}

func (client *Client) GetStaticRoute(ctx context.Context, id string) (StaticRoute, error) {
	var route StaticRoute
	current, err := client.findObject(ctx, client.siteURL(staticRoutesPath), "id", id)
	if err != nil {
		return route, fmt.Errorf("read static route: %w", err)
	}
	return route, decodeObject(current, &route)
}

func (client *Client) UpdateStaticRoute(ctx context.Context, id string, route StaticRoute) error {
	route.RouteType = nextHopRouteType
	current, err := client.findObject(ctx, client.siteURL(staticRoutesPath), "id", id)
	if err != nil {
		return fmt.Errorf("read static route before update: %w", err)
	}
	body, err := overlay(current, route)
	if err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPut, client.siteURL(staticRoutesPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update static route %q: %w", route.Name, err)
	}
	return nil
}

func (client *Client) DeleteStaticRoute(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(staticRoutesPath+"/"+id)); err != nil {
		return fmt.Errorf("delete static route: %w", err)
	}
	return nil
}
