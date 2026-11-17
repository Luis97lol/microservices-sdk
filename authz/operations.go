package authz

import (
	"context"
	"net/http"
)

type permissionPayload struct {
	AppId        string `json:"app_id"`
	CredentialID string `json:"credential_id"`
	PermissionID string `json:"permission_id"`
}

type verifyPermissionPayload struct {
	AppId        string `json:"app_id"`
	PermissionID string `json:"permission_id"`
}

func (c *client) AddPermission(ctx context.Context, permission PermissionScoped) (OperationResponse, error) {
	builder := c.requestBuilder(ctx, http.MethodPost, "/add", "").
		WithHeader("Content-Type", "application/json").
		WithJSON(permissionPayload{AppId: c.appId, CredentialID: permission.CredentialID, PermissionID: permission.PermissionID})
	return sendText(builder, "add permission")
}

func (c *client) VerifyPermission(ctx context.Context, token string, permission VerifyPermissionRequest) (OperationResponse, error) {
	builder := c.requestBuilder(ctx, http.MethodPost, "/verify", token).
		WithHeader("Content-Type", "application/json").
		WithJSON(verifyPermissionPayload{AppId: c.appId, PermissionID: permission.PermissionID})
	return sendText(builder, "verify permission")
}

func (c *client) CheckPermission(ctx context.Context, permission PermissionScoped) (OperationResponse, error) {
	builder := c.requestBuilder(ctx, http.MethodPost, "/check", "").
		WithHeader("Content-Type", "application/json").
		WithJSON(permissionPayload{AppId: c.appId, CredentialID: permission.CredentialID, PermissionID: permission.PermissionID})
	return sendText(builder, "check permission")
}

func (c *client) RemovePermission(ctx context.Context, permission PermissionScoped) (OperationResponse, error) {
	builder := c.requestBuilder(ctx, http.MethodDelete, "/remove", "").
		WithHeader("Content-Type", "application/json").
		WithJSON(permissionPayload{AppId: c.appId, CredentialID: permission.CredentialID, PermissionID: permission.PermissionID})
	return sendText(builder, "remove permission")
}
