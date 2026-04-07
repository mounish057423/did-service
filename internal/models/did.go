package models

import "time"

type VerificationMethod struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Controller   string `json:"controller"`
	PublicKeyHex string `json:"publicKeyHex"`
}

type DIDDocument struct {
	Context            []string             `json:"@context"`
	ID                 string               `json:"id"`
	VerificationMethod []VerificationMethod `json:"verificationMethod"`
	Created            time.Time            `json:"created"`
	Updated            time.Time            `json:"updated"`
}

type DIDRecord struct {
	ID           string      `json:"id"`
	DIDID        string      `json:"did_id"`
	Document     DIDDocument `json:"document"`
	PublicKeyHex string      `json:"public_key_hex"`
	PrivateKeyHex string     `json:"private_key_hex"`
	IsRevoked    bool        `json:"is_revoked"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}
