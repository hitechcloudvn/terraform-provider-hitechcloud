// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
)

// Proxmox Backup Server (folder "Proxmox Backup").

// GetPBSConnectionInfo returns the PBS connection info
// (GET /api/service/:id/pbs). Contains no secrets.
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) GetPBSConnectionInfo(ctx context.Context, serviceID string) (map[string]any, error) {
	return nil, notAvailable("GetPBSConnectionInfo", "GET service/{id}/pbs", "manage it in the client area")
}

// GetPBSCredentials returns the PBS credentials including secrets
// (GET /api/service/:id/pbs/credentials).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) GetPBSCredentials(ctx context.Context, serviceID string) (map[string]any, error) {
	return nil, notAvailable("GetPBSCredentials", "GET service/{id}/pbs/credentials", "manage it in the client area")
}

// GetPBSUsage returns backup usage (GET /api/service/:id/pbs/usage).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) GetPBSUsage(ctx context.Context, serviceID string) (map[string]any, error) {
	return nil, notAvailable("GetPBSUsage", "GET service/{id}/pbs/usage", "manage it in the client area")
}

// GetPBSMetrics returns backup metrics (GET /api/service/:id/pbs/metrics).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) GetPBSMetrics(ctx context.Context, serviceID, keys string) (map[string]any, error) {
	return nil, notAvailable("GetPBSMetrics", "GET service/{id}/pbs/metrics", "manage it in the client area")
}

// ListPBSSnapshots lists PBS snapshots (GET /api/service/:id/pbs/snapshots).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) ListPBSSnapshots(ctx context.Context, serviceID, limit string) ([]any, error) {
	return nil, notAvailable("ListPBSSnapshots", "GET service/{id}/pbs/snapshots", "manage it in the client area")
}

// ListPBSGroups lists backup groups (GET /api/service/:id/pbs/groups).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) ListPBSGroups(ctx context.Context, serviceID string) ([]any, error) {
	return nil, notAvailable("ListPBSGroups", "GET service/{id}/pbs/groups", "manage it in the client area")
}

// ChangePBSPassword changes the PBS user password
// (POST /api/service/:id/pbs/password).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) ChangePBSPassword(ctx context.Context, serviceID, password string) error {
	return notAvailable("ChangePBSPassword", "POST service/{id}/pbs/password", "manage it in the client area")
}

// RotatePBSToken rotates the PBS API token and returns the new secret
// (POST /api/service/:id/pbs/token).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) RotatePBSToken(ctx context.Context, serviceID string) (map[string]any, error) {
	return nil, notAvailable("RotatePBSToken", "POST service/{id}/pbs/token", "manage it in the client area")
}

// RevokePBSToken revokes the PBS API token
// (DELETE /api/service/:id/pbs/token).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) RevokePBSToken(ctx context.Context, serviceID string) error {
	return notAvailable("RevokePBSToken", "DELETE service/{id}/pbs/token", "manage it in the client area")
}

// Ceph S3 extras (folder "Ceph S3").

// GetS3ConnectionInfo returns the S3 connection info
// (GET /api/service/:id/s3). Contains no secrets.
func (c *Client) GetS3ConnectionInfo(ctx context.Context, serviceID string) (map[string]any, error) {
	return c.getMap(ctx, "/api/service/"+PathEscape(serviceID)+"/s3", nil)
}

// GetS3Credentials returns the S3 credentials including secrets
// (GET /api/service/:id/s3/credentials).
func (c *Client) GetS3Credentials(ctx context.Context, serviceID string) (map[string]any, error) {
	return c.getMap(ctx, "/api/service/"+PathEscape(serviceID)+"/s3/credentials", nil)
}

// GetS3Usage returns S3 usage (GET /api/service/:id/s3/usage).
func (c *Client) GetS3Usage(ctx context.Context, serviceID string) (map[string]any, error) {
	return c.getMap(ctx, "/api/service/"+PathEscape(serviceID)+"/s3/usage", nil)
}

// GetS3Metrics returns S3 metrics (GET /api/service/:id/s3/metrics).
func (c *Client) GetS3Metrics(ctx context.Context, serviceID, keys string) (map[string]any, error) {
	return c.getMap(ctx, "/api/service/"+PathEscape(serviceID)+"/s3/metrics", Query("keys", keys))
}

// RotateS3SecretKey rotates the S3 secret key
// (POST /api/service/:id/s3/key).
func (c *Client) RotateS3SecretKey(ctx context.Context, serviceID, secretKey string) (map[string]any, error) {
	return c.postMap(ctx, "/api/service/"+PathEscape(serviceID)+"/s3/key", Query("secret_key", secretKey))
}

// URL Shortener extras (folder "URL Shortener").

// GetURLShortenerConfig returns the shortener configuration
// (GET /api/url-shortener/config). No secrets are returned.
func (c *Client) GetURLShortenerConfig(ctx context.Context) (map[string]any, error) {
	return c.getMap(ctx, "/api/url-shortener/config", nil)
}

// GetURLShortenerStats returns link statistics
// (GET /api/url-shortener/stats).
func (c *Client) GetURLShortenerStats(ctx context.Context) (map[string]any, error) {
	return c.getMap(ctx, "/api/url-shortener/stats", nil)
}
