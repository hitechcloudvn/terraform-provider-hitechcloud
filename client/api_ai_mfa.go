// Copyright (c) HiTechCloud Vietnam. SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
)

// HiTechCloud AI Factory extras (folder "HiTechCloud AI Factory"): service
// provisioning mode, JSON examples, schema and the service-level instance.

// GetAIProvisioningMode returns the provisioning mode of the AI service
// (GET /api/service/:id/hitechcloud/mode).
func (c *Client) GetAIProvisioningMode(ctx context.Context, serviceID string) (map[string]any, error) {
	return c.getMap(ctx, "/api/service/"+PathEscape(serviceID)+"/hitechcloud/mode", nil)
}

// GetAIJSONExamples returns JSON payload examples
// (GET /api/service/:id/hitechcloud/examples).
func (c *Client) GetAIJSONExamples(ctx context.Context, serviceID string) (map[string]any, error) {
	return c.getMap(ctx, "/api/service/"+PathEscape(serviceID)+"/hitechcloud/examples", nil)
}

// GetAISchema returns the API schema of the AI service
// (GET /api/service/:id/hitechcloud/schema).
func (c *Client) GetAISchema(ctx context.Context, serviceID string) (map[string]any, error) {
	return c.getMap(ctx, "/api/service/"+PathEscape(serviceID)+"/hitechcloud/schema", nil)
}

// GetAIServiceInstance returns the service-level AI instance
// (GET /api/service/:id/instance).
func (c *Client) GetAIServiceInstance(ctx context.Context, serviceID string) (map[string]any, error) {
	return c.getMap(ctx, "/api/service/"+PathEscape(serviceID)+"/instance", nil)
}

// SyncAIServiceInstance synchronises the service instance
// (POST /api/service/:id/instance/sync).
func (c *Client) SyncAIServiceInstance(ctx context.Context, serviceID string) error {
	_, err := c.postMap(ctx, "/api/service/"+PathEscape(serviceID)+"/instance/sync", nil)
	return err
}

// RestartAIServiceInstance restarts the service instance
// (POST /api/service/:id/instance/restart).
func (c *Client) RestartAIServiceInstance(ctx context.Context, serviceID string) error {
	_, err := c.postMap(ctx, "/api/service/"+PathEscape(serviceID)+"/instance/restart", nil)
	return err
}

// UpdateAIServiceInstance updates the service instance
// (POST /api/service/:id/instance/update). params accepts: name, auto_delete,
// alert, tags.
func (c *Client) UpdateAIServiceInstance(ctx context.Context, serviceID string, params map[string]string) error {
	_, err := c.postMap(ctx, "/api/service/"+PathEscape(serviceID)+"/instance/update", qmap(params))
	return err
}

// RestartAIInstance restarts one AI instance
// (POST /api/service/:id/instances/:instance_id/restart).
func (c *Client) RestartAIInstance(ctx context.Context, serviceID, instanceID string) error {
	_, err := c.postMap(ctx, "/api/service/"+PathEscape(serviceID)+"/instances/"+PathEscape(instanceID)+"/restart", nil)
	return err
}

// ListAIFeaturedTemplates lists featured templates
// (GET /api/service/:id/templates/featured).
func (c *Client) ListAIFeaturedTemplates(ctx context.Context, serviceID string) ([]any, error) {
	return c.getList(ctx, "/api/service/"+PathEscape(serviceID)+"/templates/featured", nil)
}

// PasskeyV2 / EmailMfaV2 (folders "PasskeyV2", "EmailMfaV2"): multi-factor
// authentication management.

// GetPasskeyMFAStatus returns MFA status
// (GET /api/passkeyv2/status/:user_type/:user_id).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) GetPasskeyMFAStatus(ctx context.Context, userType, userID string) (map[string]any, error) {
	return nil, notAvailable("GetPasskeyMFAStatus", "GET passkeyv2/status/...", "manage it in the client area")
}

// ListPasskeyCredentials lists passkey credentials
// (GET /api/passkeyv2/credentials/:user_type/:user_id).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) ListPasskeyCredentials(ctx context.Context, userType, userID string) ([]any, error) {
	return nil, notAvailable("ListPasskeyCredentials", "GET passkeyv2/credentials/...", "manage it in the client area")
}

// DeletePasskeyCredential removes a passkey credential
// (POST /api/passkeyv2/credentials/:user_type/:user_id/delete).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) DeletePasskeyCredential(ctx context.Context, userType, userID, credentialID string) error {
	return notAvailable("DeletePasskeyCredential", "POST passkeyv2/credentials/...", "manage it in the client area")
}

// SendPasskeyEmailOTP sends an email OTP (POST /api/passkeyv2/email_otp/send).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) SendPasskeyEmailOTP(ctx context.Context, userType, userID string) error {
	return notAvailable("SendPasskeyEmailOTP", "POST passkeyv2/email_otp/send", "manage it in the client area")
}

// VerifyPasskeyEmailOTP verifies an email OTP
// (POST /api/passkeyv2/email_otp/verify).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) VerifyPasskeyEmailOTP(ctx context.Context, userType, userID, code string) (map[string]any, error) {
	return nil, notAvailable("VerifyPasskeyEmailOTP", "POST passkeyv2/email_otp/verify", "manage it in the client area")
}

// DisablePasskeyMFA disables passkey MFA
// (POST /api/passkeyv2/disable/:user_type/:user_id).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) DisablePasskeyMFA(ctx context.Context, userType, userID string) error {
	return notAvailable("DisablePasskeyMFA", "POST passkeyv2/disable/...", "manage it in the client area")
}

// GetEmailMFAStatus returns email MFA status
// (GET /api/email_mfa_v2/status/:user_type/:user_id).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) GetEmailMFAStatus(ctx context.Context, userType, userID string) (map[string]any, error) {
	return nil, notAvailable("GetEmailMFAStatus", "GET email_mfa_v2/status/...", "manage it in the client area")
}

// SendEmailMFACode sends a verification code (POST /api/email_mfa_v2/send).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) SendEmailMFACode(ctx context.Context, userType, userID, purpose string) error {
	return notAvailable("SendEmailMFACode", "POST email_mfa_v2/send", "manage it in the client area")
}

// VerifyEmailMFACode verifies a code (POST /api/email_mfa_v2/verify).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) VerifyEmailMFACode(ctx context.Context, userType, userID, code, purpose string) (map[string]any, error) {
	return nil, notAvailable("VerifyEmailMFACode", "POST email_mfa_v2/verify", "manage it in the client area")
}

// ListEmailMFACodes lists active codes (GET /api/email_mfa_v2/list/:user_type/:user_id).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) ListEmailMFACodes(ctx context.Context, userType, userID string) ([]any, error) {
	return nil, notAvailable("ListEmailMFACodes", "GET email_mfa_v2/list/...", "manage it in the client area")
}

// RevokeAllEmailMFACodes revokes every active code
// (POST /api/email_mfa_v2/revokeall).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) RevokeAllEmailMFACodes(ctx context.Context, userType, userID string) error {
	return notAvailable("RevokeAllEmailMFACodes", "POST email_mfa_v2/revokeall", "manage it in the client area")
}

// DisableEmailMFA disables email MFA (POST /api/email_mfa_v2/disable).
//
// Deprecated: not available in the HiTechCloud User API; returns ErrEndpointNotAvailable without a request.
func (c *Client) DisableEmailMFA(ctx context.Context, userType, userID string) error {
	return notAvailable("DisableEmailMFA", "POST email_mfa_v2/disable", "manage it in the client area")
}
