package authz

type PermissionScoped struct {
	CredentialID string `json:"credential_id"`
	PermissionID string `json:"permission_id"`
}

type VerifyPermissionRequest struct {
	PermissionID string `json:"permission_id"`
}

type OperationResponse struct {
	Body string
}
