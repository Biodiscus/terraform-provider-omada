package omada

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// object is a controller record exactly as the API returned it, including fields this provider does not manage.
type object map[string]any

func (client *Client) findObject(ctx context.Context, endpoint string, key string, value string) (object, error) {
	objects, err := listAll[object](ctx, client, endpoint)
	if err != nil {
		return nil, err
	}
	for _, candidate := range objects {
		if candidate[key] == value {
			return candidate, nil
		}
	}
	return nil, fmt.Errorf("%s %q: %w", key, value, ErrNotFound)
}

func (client *Client) deleteObject(ctx context.Context, endpoint string) error {
	return client.send(ctx, http.MethodDelete, endpoint, nil, nil)
}

func decodeObject(source object, target any) error {
	encoded, err := json.Marshal(source)
	if err != nil {
		return fmt.Errorf("encode controller record: %w", err)
	}
	return json.Unmarshal(encoded, target)
}

// overlay writes the managed fields on top of the current record, so settings this provider does not manage survive an update.
func overlay(current object, managed any) (object, error) {
	encoded, err := json.Marshal(managed)
	if err != nil {
		return nil, fmt.Errorf("encode managed fields: %w", err)
	}
	var changes object
	if err := json.Unmarshal(encoded, &changes); err != nil {
		return nil, fmt.Errorf("decode managed fields: %w", err)
	}
	mergeInto(current, changes)
	return current, nil
}

func mergeInto(target object, changes object) {
	for key, changed := range changes {
		changedChild, isChangedObject := changed.(map[string]any)
		targetChild, isTargetObject := target[key].(map[string]any)
		if isChangedObject && isTargetObject {
			mergeInto(targetChild, changedChild)
			continue
		}
		target[key] = changed
	}
}
