package dto

type CreateAPIKeyRequest struct {
	Name string `json:"name" validate:"required,min=3"`
}

type DeleteAPIKeyRequest struct {
	KeyID string `json:"key_id" validate:"required,uuid4"`
}

type RotateAPIKeyRequest struct {
	KeyID string `json:"key_id" validate:"required,uuid4"`
}

type APIKeyResponse struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
}

type APIKeyMetadataResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Revoked   bool   `json:"revoked"`
	CreatedAt int64  `json:"created_at"`
}
