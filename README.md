# Mini Payment Processing System

> ⚠️ **SIMULATION ONLY.** This project uses fake money. It does not connect to real
> banks, payment rails or real customer accounts. See "Not covered" at the end.

A backend service (Go + PostgreSQL) for an internal digital wallet. Users register,
log in, hold a wallet, send simulated funds to each other and view their history.
The focus is financial correctness: a double-entry ledger, atomic transfers,
concurrency safety and idempotent retries.

## Architecture
A **modular monolith**: one Go program, one PostgreSQL database, divided into layers.

| Folder | Layer | Job |
|---|---|---|
| `internal/transport/http` | HTTP | Routes, JSON, middleware (auth, request ID, logging, rate limit) |
| `internal/app` | Application | Use cases: register, login, wallets, transfers |
| `internal/domain` | Domain | Money type, wallet and transfer rules, ledger rules, error codes |
| `internal/repository/postgres` | Persistence | SQL, database transactions, locking |
| `internal/bootstrap` | Composition root | Connects everything (used by `main.go` and tests) |
| `migrations` | Database | Schema, system wallet, ledger protection triggers |

Handlers contain no money logic. See `docs/architecture.md` and `docs/erd.md`.

## Quick start
Requirements: Go, Docker Desktop.

```
cp .env.example .env            # Windows: copy .env.example .env
# edit .env and set JWT_SECRET (16+ characters)

docker compose up -d db                 # start PostgreSQL
docker compose run --rm migrate         # create tables
go run ./cmd/api                        # start the API on :8080
```
Run everything in Docker instead:
```
docker compose --profile app up -d --build api
```
Health: `GET /healthz` (alive), `GET /readyz` (database connected).

## Tests
The database must be running.
```
go test ./... -count=1                  # tests are skipped if the database is missing
REQUIRE_DB=1 go test ./... -count=1     # tests FAIL if the database is missing
```
Windows PowerShell: `$env:REQUIRE_DB = "1"; go test ./... -count=1`

Includes: unit tests for the money rules, a concurrency test (50 simultaneous transfers),
a deadlock test, idempotency tests, and API tests over real HTTP (authorization,
pagination, failures, rate limit, request IDs, ledger protection, reconciliation).

> On Windows with Smart App Control, `go test` may be blocked. Run it in Docker:
> `docker run --rm --network mini-payment-system_default -v "${PWD}:/app" -w /app -e DATABASE_URL="postgres://payment_user:payment_password@db:5432/mini_payment?sslmode=disable" golang:1.27 go test ./... -count=1`

## API
- Full specification: `docs/openapi.yaml` (open in Swagger Editor or the VS Code Swagger Viewer)
- Explanations and examples: `docs/api-design.md`
- Postman collection: `docs/postman_collection.json` (runs the whole demo with checks)

| Method | Path | Purpose |
|---|---|---|
| POST | `/api/v1/auth/register` | Register and create the default wallet |
| POST | `/api/v1/auth/login` | Get a token (expires after 15 minutes) |
| GET | `/api/v1/me` | Current user |
| GET | `/api/v1/wallets` | My wallets |
| GET | `/api/v1/wallets/{id}/balance` | Balance of my wallet |
| POST | `/api/v1/transfers` | Send money (header `Idempotency-Key` required) |
| GET | `/api/v1/transfers` | History, newest first, paginated |
| GET | `/api/v1/transfers/{id}` | One transfer (sender or receiver only) |
| POST | `/api/v1/dev/fund` | Test money, **development only** |
| GET | `/healthz`, `/readyz` | Health checks |

Example (PowerShell):
```
$r = Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/auth/login -ContentType "application/json" -Body '{"email":"abel@example.com","password":"StrongPass123"}'
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/transfers -ContentType "application/json" `
  -Headers @{ Authorization = "Bearer $($r.access_token)"; "Idempotency-Key" = [guid]::NewGuid().ToString() } `
  -Body '{"receiver_wallet_id":"<WALLET_ID>","amount_minor":25000,"currency":"ETB"}'
```
Amounts are whole numbers in santim: `25000` = 250.00 ETB.

## Key design decisions (details in `docs/decisions.md`)
- **Money:** `BIGINT` santim, never floating point.
- **Balance:** a cached `balance_minor`, updated in the same transaction as the ledger entries. `docs/reconcile.sql` checks it against the ledger (0 rows = OK).
- **Ledger:** double-entry, append-only. Database triggers refuse UPDATE, DELETE and TRUNCATE.
- **Atomicity:** transfer, debit, credit, ledger entries, audit event and idempotency result commit in one transaction.
- **Concurrency:** `SELECT ... FOR UPDATE` on both wallets, always in id order (no deadlocks).
- **Idempotency:** `Idempotency-Key` is claimed first inside the transaction, with `UNIQUE (user_id, idempotency_key)` in PostgreSQL.
- **Funding:** the SYSTEM wallet ("bank") creates test money through the ledger. The endpoint exists only when `APP_ENV=development`.
- **Security:** bcrypt, JWT (HS256, 15 minutes), ownership checks, parameterized SQL, 1 MB body limit, rate limiting, secrets only in `.env`, no passwords or tokens in logs.

## Security limitations
- Rate limit counters live in memory (one server only). A real system needs shared counters, such as Redis.
- JWT has no refresh tokens or revocation. A stolen token works until it expires.
- No email verification, MFA or account lockout.
- The JWT secret is one shared key from the environment. Real systems use a secrets manager and key rotation.
- No TLS in this project. Run behind HTTPS in any real setting.

## Not covered (simulation scope)
Real bank or payment-rail integration, merchant settlement, cash-out, FX, production
KYC/AML, fraud detection, regulatory reporting, formal audit and retention rules, and
any frontend or mobile app. Before real money could be handled, all of these, plus
a security review, penetration testing and operational monitoring, would be required.
