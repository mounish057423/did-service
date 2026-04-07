CREATE TABLE IF NOT EXISTS did_documents (
    id UUID PRIMARY KEY,
    did_id TEXT UNIQUE NOT NULL,
    document JSONB NOT NULL,
    public_key_hex TEXT NOT NULL,
    private_key_hex TEXT NOT NULL,
    is_revoked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_did_documents_did_id ON did_documents (did_id);
