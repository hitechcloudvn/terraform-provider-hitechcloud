// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Generic lenient helpers shared by the endpoint groups below. The API ships
// no response examples, so read endpoints return the unwrapped payload as
// map[string]any / []any and callers pick the fields they need.

// qmap converts a plain map into url.Values, skipping empty values.
func qmap(m map[string]string) url.Values {
	q := url.Values{}
	for k, v := range m {
		if v != "" {
			q.Set(k, v)
		}
	}
	return q
}

// getMap GETs path and returns the unwrapped payload as an object.
func (c *Client) getMap(ctx context.Context, path string, q url.Values) (map[string]any, error) {
	var raw any
	if err := c.Get(ctx, path, q, &raw); err != nil {
		return nil, err
	}
	return AsMapAny(raw), nil
}

// getList GETs path and returns the collection items.
func (c *Client) getList(ctx context.Context, path string, q url.Values) ([]any, error) {
	var raw any
	if err := c.Get(ctx, path, q, &raw); err != nil {
		return nil, err
	}
	return ExtractList(raw), nil
}

// postMap POSTs to path and returns the unwrapped payload (may be empty).
func (c *Client) postMap(ctx context.Context, path string, q url.Values) (map[string]any, error) {
	var raw any
	if err := c.Post(ctx, path, q, &raw); err != nil {
		return nil, err
	}
	return AsMapAny(raw), nil
}

// putMap PUTs to path and returns the unwrapped payload (may be empty).
func (c *Client) putMap(ctx context.Context, path string, q url.Values) (map[string]any, error) {
	var raw any
	if err := c.Put(ctx, path, q, &raw); err != nil {
		return nil, err
	}
	return AsMapAny(raw), nil
}

// deleteMap DELETEs path and returns the unwrapped payload (may be empty).
func (c *Client) deleteMap(ctx context.Context, path string, q url.Values) (map[string]any, error) {
	var raw any
	if err := c.Delete(ctx, path, q, &raw); err != nil {
		return nil, err
	}
	return AsMapAny(raw), nil
}

// GetRaw GETs path and returns the raw response body, for binary or PEM
// downloads (certificate files, ticket attachments, ...). The SDK decodes
// non-JSON bodies into {"data": "<body>"}; that string is returned as is.
func (c *Client) GetRaw(ctx context.Context, path string, q url.Values) ([]byte, error) {
	data, err := c.SDK().Do(ctx, http.MethodGet, sdkPath(path), nil, flatten(q))
	if err != nil {
		return nil, convertError(err)
	}
	if len(data) == 1 {
		if s, ok := data["data"].(string); ok {
			return []byte(s), nil
		}
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("encoding response: %w", err)
	}
	return raw, nil
}
