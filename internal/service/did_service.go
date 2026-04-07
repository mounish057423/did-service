package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"did-service/internal/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type didRepository interface {
	Create(ctx context.Context, rec models.DIDRecord) error
	GetByDID(ctx context.Context, didID string) (*models.DIDRecord, error)
	Revoke(ctx context.Context, didID string) error
}

type cacheRepository interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string) error
	Del(ctx context.Context, key string) error
}

type DIDService struct {
	repo      didRepository
	cache     cacheRepository
	cryptoSvc *CryptoService
}

func NewDIDService(repo didRepository, cache cacheRepository, cryptoSvc *CryptoService) *DIDService {
	return &DIDService{repo: repo, cache: cache, cryptoSvc: cryptoSvc}
}

func (s *DIDService) CreateDID(ctx context.Context, _ models.CreateDIDRequest) (*models.CreateDIDResponse, error) {
	id := uuid.New()
	didID := "did:jm:" + id.String()

	_, _, privateKeyHex, publicKeyHex, err := s.cryptoSvc.GenerateKeyPair()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	doc := models.DIDDocument{
		Context: []string{"https://www.w3.org/ns/did/v1"},
		ID:      didID,
		VerificationMethod: []models.VerificationMethod{
			{
				ID:           didID + "#key-1",
				Type:         "EcdsaSecp256k1VerificationKey2019",
				Controller:   didID,
				PublicKeyHex: publicKeyHex,
			},
		},
		Created: now,
		Updated: now,
	}

	docBytes, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	signature, err := s.cryptoSvc.SignMessage(privateKeyHex, string(docBytes))
	if err != nil {
		return nil, err
	}

	rec := models.DIDRecord{
		ID:            id.String(),
		DIDID:         didID,
		Document:      doc,
		PublicKeyHex:  publicKeyHex,
		PrivateKeyHex: privateKeyHex,
		IsRevoked:     false,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.repo.Create(ctx, rec); err != nil {
		return nil, err
	}

	return &models.CreateDIDResponse{
		DID:           didID,
		Document:      doc,
		PrivateKeyHex: privateKeyHex,
		Signature:     signature,
	}, nil
}

func (s *DIDService) ResolveDID(ctx context.Context, didID string) (*models.DIDDocument, error) {
	cacheKey := "did:" + didID
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
		var doc models.DIDDocument
		if err := json.Unmarshal([]byte(cached), &doc); err == nil {
			return &doc, nil
		}
	}

	rec, err := s.repo.GetByDID(ctx, didID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, errors.New("did not found")
	}
	if rec.IsRevoked {
		return nil, errors.New("did revoked")
	}

	docBytes, _ := json.Marshal(rec.Document)
	_ = s.cache.Set(ctx, cacheKey, string(docBytes))
	return &rec.Document, nil
}

func (s *DIDService) VerifyDID(ctx context.Context, req models.VerifyRequest) (bool, error) {
	rec, err := s.repo.GetByDID(ctx, req.DID)
	if err != nil {
		return false, err
	}
	if rec == nil {
		return false, errors.New("did not found")
	}
	if rec.IsRevoked {
		return false, errors.New("did revoked")
	}
	if len(rec.Document.VerificationMethod) == 0 {
		return false, errors.New("missing verification method")
	}
	publicKeyHex := rec.Document.VerificationMethod[0].PublicKeyHex
	return s.cryptoSvc.VerifySignature(publicKeyHex, req.Message, req.Signature)
}

func (s *DIDService) RevokeDID(ctx context.Context, didID string) error {
	if err := s.repo.Revoke(ctx, didID); err != nil {
		return err
	}
	return s.cache.Del(ctx, "did:"+didID)
}

func (s *DIDService) DIDStatus(ctx context.Context, didID string) (*models.StatusResponse, error) {
	rec, err := s.repo.GetByDID(ctx, didID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("did not found")
	}
	return &models.StatusResponse{DID: didID, IsRevoked: rec.IsRevoked}, nil
}

func IsCacheMiss(err error) bool {
	return errors.Is(err, redis.Nil)
}
