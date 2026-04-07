package models

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type CreateDIDRequest struct {
	Subject  string                 `json:"subject"`
	Metadata map[string]interface{} `json:"metadata"`
}

type CreateDIDResponse struct {
	DID           string      `json:"did"`
	Document      DIDDocument `json:"document"`
	PrivateKeyHex string      `json:"privateKeyHex"`
	Signature     string      `json:"signature"`
}

type VerifyRequest struct {
	DID       string `json:"did" binding:"required"`
	Message   string `json:"message" binding:"required"`
	Signature string `json:"signature" binding:"required"`
}

type VerifyResponse struct {
	Valid bool `json:"valid"`
}

type StatusResponse struct {
	DID       string `json:"did"`
	IsRevoked bool   `json:"isRevoked"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
