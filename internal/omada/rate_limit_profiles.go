package omada

import (
	"context"
	"fmt"
	"net/http"
)

const rateLimitProfilesPath = "setting/profiles/rateLimits"

// Limits are in kilobits per second, between 1 and 10485760. A limit is only sent while it is enabled.
type RateLimitProfile struct {
	ID               string `json:"id,omitempty"`
	Name             string `json:"name"`
	DownLimitEnabled bool   `json:"downLimitEnable"`
	DownLimit        int64  `json:"downLimit,omitempty"`
	UpLimitEnabled   bool   `json:"upLimitEnable"`
	UpLimit          int64  `json:"upLimit,omitempty"`
}

type createdObject struct {
	ID string `json:"id"`
}

func (client *Client) CreateRateLimitProfile(ctx context.Context, profile RateLimitProfile) (string, error) {
	var created createdObject
	if err := client.send(ctx, http.MethodPost, client.siteURL(rateLimitProfilesPath), profile, &created); err != nil {
		return "", fmt.Errorf("create rate limit profile %q: %w", profile.Name, err)
	}
	return created.ID, nil
}

func (client *Client) GetRateLimitProfile(ctx context.Context, id string) (RateLimitProfile, error) {
	var profile RateLimitProfile
	current, err := client.findObject(ctx, client.siteURL(rateLimitProfilesPath), "id", id)
	if err != nil {
		return profile, fmt.Errorf("read rate limit profile: %w", err)
	}
	return profile, decodeObject(current, &profile)
}

func (client *Client) UpdateRateLimitProfile(ctx context.Context, id string, profile RateLimitProfile) error {
	current, err := client.findObject(ctx, client.siteURL(rateLimitProfilesPath), "id", id)
	if err != nil {
		return fmt.Errorf("read rate limit profile before update: %w", err)
	}
	body, err := overlay(current, profile)
	if err != nil {
		return err
	}
	if err := client.send(ctx, http.MethodPatch, client.siteURL(rateLimitProfilesPath+"/"+id), body, nil); err != nil {
		return fmt.Errorf("update rate limit profile %q: %w", profile.Name, err)
	}
	return nil
}

func (client *Client) DeleteRateLimitProfile(ctx context.Context, id string) error {
	if err := client.deleteObject(ctx, client.siteURL(rateLimitProfilesPath+"/"+id)); err != nil {
		return fmt.Errorf("delete rate limit profile: %w", err)
	}
	return nil
}
