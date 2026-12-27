// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

// Package client adapts the official HiTechCloud Go SDK
// (github.com/hitechcloudvn/hitechcloud-sdk/sdk/go/v2) to the needs of the
// Terraform provider.
//
// The SDK owns the whole HTTP layer: base URL presets (production, ote),
// bearer authentication with personal access tokens (hbuat_...) or JWTs,
// lazy login, one refresh on 401, timeouts and bounded retries (429 for every
// method, honouring Retry-After; 502/503/504 and network errors for GET only,
// so orders and other writes are never sent twice). This package adds only
// what Terraform needs on top: typed helpers per endpoint, lenient decoding of
// the HostBill-style response envelopes and a single error type (APIError)
// so resources can tell "not found" from real failures.
//
// Request parameters travel as query parameters for GET and as a JSON body
// for POST/PUT/DELETE, exactly like the SDK and the reseller modules do.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	hitechcloud "github.com/hitechcloudvn/hitechcloud-sdk/sdk/go/v2"
)

const (
	// DefaultEndpoint is the production User API base URL.
	DefaultEndpoint = hitechcloud.ProductionURL

	// OTEEndpoint is the OTE sandbox User API base URL.
	OTEEndpoint = hitechcloud.OTEURL

	// DefaultTimeout is the default per-request timeout.
	DefaultTimeout = 60 * time.Second

	// DefaultMaxRetries is the default number of retries (see package doc).
	DefaultMaxRetries = 3

	// DefaultRetryWaitMax caps a single wait between retries.
	DefaultRetryWaitMax = 30 * time.Second

	defaultUserAgent = "terraform-provider-hitechcloud"
)

// Config configures a Client.
type Config struct {
	// Endpoint is the API base URL or an SDK preset name ("production",
	// "ote"). "/api" is appended when missing, so both
	// "https://api.hitechcloud.vn" and "https://api.hitechcloud.vn/api" work.
	Endpoint string

	// Token is a personal access token (hbuat_...) or a JWT from POST /login.
	// Never logged.
	Token string

	// RefreshToken renews a JWT access token on 401 (POST /token).
	RefreshToken string

	// Username/Password enable lazy login when no token is set.
	Username string
	Password string

	// UserAgent is appended to the SDK User-Agent.
	UserAgent string

	// Timeout is the per-request timeout.
	Timeout time.Duration

	// MaxRetries is the retry limit handed to the SDK. Negative disables retries.
	MaxRetries int

	// RetryWaitMin is kept for backwards compatibility and ignored (the SDK
	// uses exponential backoff from 500ms).
	RetryWaitMin time.Duration

	// RetryWaitMax caps a single wait between retries; a longer Retry-After
	// is not waited for and the 429 is returned to the caller.
	RetryWaitMax time.Duration

	// HTTPClient optionally overrides the underlying *http.Client.
	HTTPClient *http.Client
}

// Client is the HiTechCloud User API client used by the provider.
type Client struct {
	mu      sync.RWMutex
	sdk     *hitechcloud.HiTechCloud
	cfg     Config
	baseURL *url.URL

	// Logf, when non-nil, receives debug lines (never secrets).
	Logf func(format string, args ...any)
}

// NormalizeEndpoint resolves presets and appends "/api" when missing.
func NormalizeEndpoint(endpoint string) (string, error) {
	if strings.TrimSpace(endpoint) == "" {
		endpoint = DefaultEndpoint
	}
	if _, ok := hitechcloud.Presets[strings.ToLower(strings.TrimSpace(endpoint))]; !ok {
		u, err := url.Parse(strings.TrimSpace(endpoint))
		if err != nil {
			return "", fmt.Errorf("invalid endpoint %q: %w", endpoint, err)
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return "", fmt.Errorf("invalid endpoint %q: scheme must be http or https", endpoint)
		}
	}
	base, err := hitechcloud.ResolveBaseURL(endpoint)
	if err != nil {
		return "", err
	}
	base = strings.TrimRight(base, "/")
	if !strings.HasSuffix(base, "/api") {
		base += "/api"
	}
	return base, nil
}

// IsOTE reports whether endpoint points at the OTE sandbox host.
func IsOTE(endpoint string) bool {
	base, err := NormalizeEndpoint(endpoint)
	if err != nil {
		return false
	}
	u, err := url.Parse(base)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Hostname(), "ote.hitechcloud.vn")
}

// New validates cfg and returns a ready-to-use Client.
func New(cfg Config) (*Client, error) {
	base, err := NormalizeEndpoint(cfg.Endpoint)
	if err != nil {
		return nil, err
	}
	cfg.Endpoint = base
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	switch {
	case cfg.MaxRetries < 0:
		cfg.MaxRetries = 0
	case cfg.MaxRetries == 0:
		cfg.MaxRetries = DefaultMaxRetries
	}
	if cfg.RetryWaitMax <= 0 {
		cfg.RetryWaitMax = DefaultRetryWaitMax
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = defaultUserAgent
	}
	u, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint %q: %w", base, err)
	}
	c := &Client{cfg: cfg, baseURL: u}
	if err := c.rebuild(cfg.Token, cfg.RefreshToken); err != nil {
		return nil, err
	}
	return c, nil
}

// rebuild (re)creates the SDK client with the given token pair.
func (c *Client) rebuild(token, refresh string) error {
	opts := []hitechcloud.ClientOption{
		hitechcloud.WithBaseURL(c.cfg.Endpoint),
		hitechcloud.WithTimeout(c.cfg.Timeout),
		hitechcloud.WithMaxRetries(c.cfg.MaxRetries),
		hitechcloud.WithMaxRetryDelay(c.cfg.RetryWaitMax),
		hitechcloud.WithUserAgent(c.cfg.UserAgent),
	}
	if c.cfg.HTTPClient != nil {
		opts = append(opts, hitechcloud.WithHTTPClient(c.cfg.HTTPClient))
	}
	// Always pass explicit values so the SDK does not fall back to the
	// environment behind the provider's back. A single space is trimmed to
	// "" by the SDK and blocks the env lookup.
	if token == "" {
		token = " "
	}
	opts = append(opts, hitechcloud.WithToken(token))
	if refresh != "" {
		opts = append(opts, hitechcloud.WithRefreshToken(refresh))
	}
	sdk, err := hitechcloud.NewClient(opts...)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.sdk = sdk
	c.mu.Unlock()
	return nil
}

// SDK returns the underlying official SDK client.
func (c *Client) SDK() *hitechcloud.HiTechCloud {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sdk
}

// BaseURL returns the resolved API base URL (ends with /api).
func (c *Client) BaseURL() string {
	return c.baseURL.String()
}

// IsOTE reports whether this client talks to the OTE sandbox.
func (c *Client) IsOTE() bool {
	return strings.EqualFold(c.baseURL.Hostname(), "ote.hitechcloud.vn")
}

// SetToken replaces the bearer token (keeps the refresh token).
func (c *Client) SetToken(token string) {
	_ = c.rebuild(token, c.RefreshTokenString())
}

// TokenString returns the current bearer token.
func (c *Client) TokenString() string {
	return strings.TrimSpace(c.SDK().Token())
}

// SetRefreshToken stores the refresh token used for automatic renewal.
func (c *Client) SetRefreshToken(token string) {
	_ = c.rebuild(c.TokenString(), token)
}

// RefreshTokenString returns the current refresh token.
func (c *Client) RefreshTokenString() string {
	return c.SDK().RefreshToken()
}

// Verb helpers ---------------------------------------------------------------

// Get performs a GET request (params as query string) and decodes the
// unwrapped JSON response into out when out is non-nil.
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	return c.do(ctx, http.MethodGet, path, query, out)
}

// Post performs a POST request; params travel as a JSON body.
func (c *Client) Post(ctx context.Context, path string, query url.Values, out any) error {
	return c.do(ctx, http.MethodPost, path, query, out)
}

// Put performs a PUT request; params travel as a JSON body.
func (c *Client) Put(ctx context.Context, path string, query url.Values, out any) error {
	return c.do(ctx, http.MethodPut, path, query, out)
}

// Delete performs a DELETE request; params travel as a JSON body.
func (c *Client) Delete(ctx context.Context, path string, query url.Values, out any) error {
	return c.do(ctx, http.MethodDelete, path, query, out)
}

// DoJSON sends body as a JSON document (nested objects allowed) and decodes
// the unwrapped response into out. Used by the order endpoints whose
// `custom`, `data` and `nameservers` parameters are structured.
func (c *Client) DoJSON(ctx context.Context, method, path string, body map[string]any, out any) error {
	var payload any
	if len(body) > 0 {
		payload = body
	}
	return c.send(ctx, method, path, payload, nil, out)
}

// sdkPath strips the legacy "/api" prefix used throughout this package; the
// SDK base URL already ends with /api.
func sdkPath(path string) string {
	if path == "/api" {
		return "/"
	}
	if strings.HasPrefix(path, "/api/") {
		return path[len("/api"):]
	}
	return path
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, out any) error {
	if method == http.MethodGet {
		return c.send(ctx, method, path, nil, flatten(query), out)
	}
	var body any
	if len(query) > 0 {
		body = valuesToBody(query)
	}
	return c.send(ctx, method, path, body, nil, out)
}

func (c *Client) send(ctx context.Context, method, path string, body any, params map[string]string, out any) error {
	p := sdkPath(path)
	c.debug("%s %s", method, p)
	data, err := c.SDK().Do(ctx, method, p, body, params)
	if err != nil {
		return convertError(err)
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("decoding response from %s: %w", p, err)
	}
	// Some API failures are reported with HTTP 200 and a failure envelope.
	if apiErr := envelopeError(http.StatusOK, raw); apiErr != nil {
		return apiErr
	}
	if out == nil {
		return nil
	}
	payload, err := unwrapJSON(raw)
	if err != nil {
		return fmt.Errorf("decoding response from %s: %w", p, err)
	}
	normalized, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("decoding response from %s: %w", p, err)
	}
	if err := json.Unmarshal(normalized, out); err != nil {
		return fmt.Errorf("decoding response from %s: %w", p, err)
	}
	return nil
}

// convertError maps SDK errors to *APIError so callers can use IsNotFound.
func convertError(err error) error {
	status := hitechcloud.StatusCodeOf(err)
	if status == 0 {
		return err
	}
	var base *hitechcloud.HiTechCloudError
	msg := ""
	var body []byte
	switch e := err.(type) {
	case *hitechcloud.AuthenticationError:
		base = &e.HiTechCloudError
	case *hitechcloud.AuthorizationError:
		base = &e.HiTechCloudError
	case *hitechcloud.NotFoundError:
		base = &e.HiTechCloudError
	case *hitechcloud.ValidationError:
		base = &e.HiTechCloudError
	case *hitechcloud.ServerError:
		base = &e.HiTechCloudError
	case *hitechcloud.RateLimitError:
		base = &e.HiTechCloudError
		if e.RetryAfter > 0 {
			msg = fmt.Sprintf(" (retry after %ds)", e.RetryAfter)
		}
	case *hitechcloud.HiTechCloudError:
		base = e
	}
	if base != nil {
		body = base.Body
	}
	apiErr := newAPIError(status, body)
	if apiErr.Message == http.StatusText(status) && base != nil && base.Message != "" && !strings.HasPrefix(base.Message, "HTTP ") {
		apiErr.Message = base.Message
	}
	apiErr.Message += msg
	return apiErr
}

// flatten converts url.Values into the SDK's map[string]string query form.
// Repeated keys are joined with commas.
func flatten(q url.Values) map[string]string {
	if len(q) == 0 {
		return nil
	}
	out := make(map[string]string, len(q))
	for k, v := range q {
		out[k] = strings.Join(v, ",")
	}
	return out
}

// valuesToBody converts url.Values into a JSON body: repeated keys (or keys
// ending in "[]") become arrays and "true"/"false" become booleans, so PHP
// never sees the truthy string "false".
func valuesToBody(q url.Values) map[string]any {
	out := make(map[string]any, len(q))
	for k, v := range q {
		key := strings.TrimSuffix(k, "[]")
		if len(v) > 1 || key != k {
			out[key] = append([]string(nil), v...)
			continue
		}
		if len(v) == 0 {
			continue
		}
		switch v[0] {
		case "true":
			out[key] = true
		case "false":
			out[key] = false
		default:
			out[key] = v[0]
		}
	}
	return out
}

func (c *Client) debug(format string, args ...any) {
	if c.Logf != nil {
		c.Logf(format, args...)
	}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Query builds url.Values from alternating key/value pairs. Empty values are
// skipped so optional parameters are simply omitted from the request.
func Query(kv ...string) url.Values {
	q := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		if kv[i+1] == "" {
			continue
		}
		q.Set(kv[i], kv[i+1])
	}
	return q
}

// QueryBool adds a boolean parameter only when v is set.
func QueryBool(q url.Values, key string, v *bool) {
	if v != nil {
		q.Set(key, strconv.FormatBool(*v))
	}
}

// JSONQuery marshals v to JSON and sets it as a query parameter. Used for the
// few parameters documented as objects/arrays (e.g. `tags`, `envs`,
// `launch_configuration`). Empty JSON documents are skipped.
func JSONQuery(q url.Values, key string, v any) error {
	if v == nil {
		return nil
	}
	if rm, ok := v.(json.RawMessage); ok {
		if len(bytes.TrimSpace(rm)) == 0 {
			return nil
		}
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encoding %s: %w", key, err)
	}
	if string(raw) == "null" || string(raw) == "{}" || string(raw) == "[]" {
		return nil
	}
	q.Set(key, string(raw))
	return nil
}

// PathEscape escapes a single path segment.
func PathEscape(s string) string {
	return url.PathEscape(s)
}

// IsNotFound reports whether err indicates a missing API object (HTTP 404).
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}
