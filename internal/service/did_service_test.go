package service

import (
	"context"
	"testing"

	"did-service/internal/models"
)

type mockDIDRepo struct {
	record *models.DIDRecord
}

func (m *mockDIDRepo) Create(_ context.Context, rec models.DIDRecord) error {
	m.record = &rec
	return nil
}
func (m *mockDIDRepo) GetByDID(_ context.Context, didID string) (*models.DIDRecord, error) {
	if m.record != nil && m.record.DIDID == didID {
		return m.record, nil
	}
	return nil, nil
}
func (m *mockDIDRepo) Revoke(_ context.Context, didID string) error {
	if m.record != nil && m.record.DIDID == didID {
		m.record.IsRevoked = true
	}
	return nil
}

type mockCache struct{}

func (m *mockCache) Get(context.Context, string) (string, error) { return "", context.Canceled }
func (m *mockCache) Set(context.Context, string, string) error   { return nil }
func (m *mockCache) Del(context.Context, string) error           { return nil }

func TestCreateDID(t *testing.T) {
	repo := &mockDIDRepo{}
	svc := NewDIDService(repo, &mockCache{}, NewCryptoService())
	resp, err := svc.CreateDID(context.Background(), models.CreateDIDRequest{})
	if err != nil {
		t.Fatalf("CreateDID failed: %v", err)
	}
	if resp.DID == "" {
		t.Fatal("expected did")
	}
	if repo.record == nil {
		t.Fatal("expected record to be saved")
	}
}
