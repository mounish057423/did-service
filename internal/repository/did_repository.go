package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"did-service/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DIDRepository struct {
	pool *pgxpool.Pool
}

func NewDIDRepository(dbURL string) (*DIDRepository, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, err
	}
	return &DIDRepository{pool: pool}, nil
}

func (r *DIDRepository) Close() {
	r.pool.Close()
}

func (r *DIDRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *DIDRepository) Create(ctx context.Context, rec models.DIDRecord) error {
	docBytes, err := json.Marshal(rec.Document)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO did_documents (id, did_id, document, public_key_hex, private_key_hex, is_revoked, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, rec.ID, rec.DIDID, docBytes, rec.PublicKeyHex, rec.PrivateKeyHex, rec.IsRevoked, rec.CreatedAt, rec.UpdatedAt)
	return err
}

func (r *DIDRepository) GetByDID(ctx context.Context, didID string) (*models.DIDRecord, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, did_id, document, public_key_hex, private_key_hex, is_revoked, created_at, updated_at
		FROM did_documents WHERE did_id=$1
	`, didID)
	var rec models.DIDRecord
	var docBytes []byte
	err := row.Scan(&rec.ID, &rec.DIDID, &docBytes, &rec.PublicKeyHex, &rec.PrivateKeyHex, &rec.IsRevoked, &rec.CreatedAt, &rec.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(docBytes, &rec.Document); err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *DIDRepository) Revoke(ctx context.Context, didID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE did_documents SET is_revoked=true, updated_at=NOW() WHERE did_id=$1`, didID)
	return err
}
