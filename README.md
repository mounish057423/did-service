# DID Issuance & Verification Service

Production-ready Go microservice inspired by the W3C DID specification and a Jupiter Meta DID use case. It issues DIDs, signs DID Documents, resolves from cache/DB, verifies signatures, and supports revocation.

## Project Brief

- **Purpose**: This service provides a DID backend aligned with W3C DID ideas for creating, resolving, verifying, and revoking decentralized identities.
- **Main value**: It combines secure cryptography (ECDSA P-256), fast resolution (Redis cache), and reliable persistence (PostgreSQL).
- **Who it helps**: Teams building identity systems that need a practical DID issuance and verification API.

## Architecture

```
Client -> Gin API -> DID Service -> PostgreSQL
                    \-> Redis Cache
                    \-> Crypto Service (ECDSA P-256)
```

- **Gin API** handles incoming HTTP requests and routes them to the correct DID operations.
- **DID Service** contains core business logic for DID lifecycle flows.
- **PostgreSQL** stores DID records, DID documents, key material (demo), and revocation state.
- **Redis** speeds up DID resolution by serving hot documents from cache.
- **Crypto Service** performs key generation, signing, and signature verification.

## Prerequisites

- Go 1.21+
- PostgreSQL 15+
- Redis 7+
- Docker + Docker Compose (optional)

- **Go** is needed to run/build the service and tests.
- **PostgreSQL** is the source of truth for DID data.
- **Redis** reduces repeated DB reads during DID resolution.
- **Docker setup** is optional but simplifies local startup.

## Local Setup

1. Copy `.env.example` to `.env`.
2. Create DB and run migration:
   - `make migrate`
3. Install dependencies:
   - `go mod tidy`
4. Run service:
   - `make run`

- Copying env file configures ports, DB/Redis connections, and log level.
- Migration creates the `did_documents` table and index.
- `go mod tidy` ensures dependencies are available.
- `make run` starts the API server locally.

## Docker Setup

- `make docker-up`
- `make docker-down`

- `docker-up` launches service, PostgreSQL, and Redis containers.
- `docker-down` stops and tears down the running stack.

## API Endpoints

- `POST /api/v1/did`
- `GET /api/v1/did/:did_id`
- `POST /api/v1/did/verify`
- `DELETE /api/v1/did/:did_id/revoke`
- `GET /api/v1/did/:did_id/status`
- `GET /health`
- `GET /swagger/index.html`

- **Create DID**: Generates keys, builds DID document, signs it, and stores the result.
- **Resolve DID**: Checks Redis first, then PostgreSQL on cache miss.
- **Verify DID signature**: Validates signature against the DID public key.
- **Revoke DID**: Marks DID as revoked and removes cached copy.
- **DID status**: Returns whether DID is active or revoked.
- **Health**: Reports service/DB/Redis readiness.
- **Swagger UI**: Provides interactive endpoint documentation.

### Curl Examples

Create DID:
```bash
curl -X POST http://localhost:8080/api/v1/did -H "Content-Type: application/json" -d '{"subject":"user@example.com","metadata":{"role":"admin"}}'
```

Resolve DID:
```bash
curl http://localhost:8080/api/v1/did/did:jm:550e8400-e29b-41d4-a716-446655440000
```

Verify Signature:
```bash
curl -X POST http://localhost:8080/api/v1/did/verify -H "Content-Type: application/json" -d '{"did":"did:jm:550e8400-e29b-41d4-a716-446655440000","message":"hello","signature":"<hex-signature>"}'
```

Revoke:
```bash
curl -X DELETE http://localhost:8080/api/v1/did/did:jm:550e8400-e29b-41d4-a716-446655440000/revoke
```

Status:
```bash
curl http://localhost:8080/api/v1/did/did:jm:550e8400-e29b-41d4-a716-446655440000/status
```

## How Crypto Works

The service generates an ECDSA key pair on curve P-256. The DID document is hashed with SHA-256 and signed using the private key. Verification uses the public key from the DID document and validates the ASN.1 DER signature bytes.

- **Key generation** uses ECDSA with P-256.
- **Signing** hashes input using SHA-256 before producing DER-encoded signature bytes.
- **Verification** checks signature validity with DID document public key.

## Future Improvements

- Store private keys in HSM or Vault instead of DB.
- Add JWT/OAuth2 auth middleware.
- Add distributed rate limiting via Redis.
- Add DID Document versioning and audit logs.
- Add OpenTelemetry tracing and Prometheus metrics.

- These upgrades focus on stronger security, better scalability, traceability, and production observability.
