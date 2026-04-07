package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"did-service/internal/models"

	"github.com/gin-gonic/gin"
)

type mockService struct{}

func (m *mockService) CreateDID(_ context.Context, _ models.CreateDIDRequest) (*models.CreateDIDResponse, error) {
	return &models.CreateDIDResponse{
		DID: "did:jm:550e8400-e29b-41d4-a716-446655440000",
		Document: models.DIDDocument{
			Context: []string{"https://www.w3.org/ns/did/v1"},
			ID:      "did:jm:550e8400-e29b-41d4-a716-446655440000",
			Created: time.Now().UTC(),
			Updated: time.Now().UTC(),
		},
		PrivateKeyHex: "abc",
		Signature:     "def",
	}, nil
}
func (m *mockService) ResolveDID(_ context.Context, didID string) (*models.DIDDocument, error) {
	return &models.DIDDocument{ID: didID}, nil
}
func (m *mockService) VerifyDID(_ context.Context, _ models.VerifyRequest) (bool, error) {
	return true, nil
}
func (m *mockService) RevokeDID(_ context.Context, _ string) error { return nil }
func (m *mockService) DIDStatus(_ context.Context, didID string) (*models.StatusResponse, error) {
	return &models.StatusResponse{DID: didID, IsRevoked: false}, nil
}

func TestCreateDIDHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewDIDHandler(&mockService{})
	r.POST("/api/v1/did", h.CreateDID)

	body, _ := json.Marshal(models.CreateDIDRequest{Subject: "user@example.com"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/did", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
}
