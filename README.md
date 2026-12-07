# Mini Payment Processing System

> ⚠️ **SIMULATION ONLY.** This project uses fake money. It does not connect to real
> banks, payment rails or real customer accounts. See "Not covered" at the end.

A backend service (Go + PostgreSQL) for an internal digital wallet. Users register,
log in, hold a wallet, send simulated funds to each other and view their history.
The focus is financial correctness: a double-entry ledger, atomic transfers,
concurrency safety and idempotent retries.

## Architecture
A **modular monolith**: one Go program, one PostgreSQL database, divided into layers.
Microservices are not used, because a transfer must commit in ONE database transaction.

![Architecture](docs/architecture.png)

| Folder | Layer | Job |
|---|---|---|
| `internal/transport/http` | HTTP | Routes, JSON, middleware (auth, request ID, logging, rate limit) |
| `internal/app` | Application | Use cases: register, login, wallets, transfers |
| `internal/domain` | Domain | Money type, wallet and transfer rules, ledger rules, error codes |
| `internal/repository/postgres` | Persistence | SQL, database transactions, locking |
| `internal/bootstrap` | Composition root | Connects everything (used by `main.go` and tests) |
| `migrations` | Database | Schema, system wallet, ledger protection triggers |

Handlers contain no money logic. The domain layer knows nothing about HTTP or SQL.

### Database
![ERD](docs/erd.png)

Keys, constraints, indexes and deletion rules are explained in `docs/erd.md`.

## Quick start
Requirements: Go and Docker Desktop.

```
cp .env.example .env            # Windows: copy .env.example .env
# edit .env and set JWT_SECRET (16 or more characters)

docker compose up -d db                 # start PostgreSQL
docker compose run --rm migrate         # create tables (8 migrations)
go run ./cmd/api                        # start the API on http://localhost:8080
```

Run everything in Docker instead:
```
docker compose --profile app up -d --build api
```

Check it works:
```
curl http://localhost:8080/healthz      # alive
curl http://localhost:8080/readyz       # alive and database connected
```

### Demo data (optional)
```
docker compose exec -T db psql -U payment_user -d mini_payment < seeds/seed.sql
```
Windows PowerShell:
```
Get-Content seeds\seed.sql | docker compose exec -T db psql -U payment_user -d mini_payment
```
This creates `seed.abel@example.com` (with 1,000.00 ETB) and `seed.sara@example.com`.
Password for both: `StrongPass123`. It is safe to run twice.

### Test money (development only)
`POST /api/v1/dev/fund` with a Bearer token and `{"amount_minor": 100000}` gives 1,000.00 ETB
to your own wallet. The route exists only when `APP_ENV=development`.

## Tests
The database must be running.
```
go test ./... -count=1                  # tests are SKIPPED if the database is missing
REQUIRE_DB=1 go test ./... -count=1     # tests FAIL if the database is missing
```
Windows PowerShell: `$env:REQUIRE_DB = "1"; go test ./... -count=1`

Included:
- Unit tests for the money rules, JWT, passwords, cursors, error handling and rate limiting.
- A **concurrency test**: 50 simultaneous transfers from a wallet that can afford only 10. Exactly 10 succeed and the balance ends at exactly 0.
- A deadlock test (A to B and B to A at the same time).
- Idempotency tests (retry, conflict, missing key, 20 identical parallel requests).
- 12 API tests over real HTTP: authorization, pagination, failures, rate limit, request IDs, ledger protection and reconciliation.

> On Windows with Smart App Control, `go test` may be blocked. Run it in Docker:
> `docker run --rm --network mini-payment-system_default -v "${PWD}:/app" -w /app -e DATABASE_URL="postgres://payment_user:payment_password@db:5432/mini_payment?sslmode=disable" golang:1.27 go test ./... -count=1`

## API
- Full specification: `docs/openapi.yaml` (open it in Swagger Editor or the VS Code Swagger Viewer)
- Explanations and examples: `docs/api-design.md`
- Postman collection: `docs/postman_collection.json` (import it and click Run collection)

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

Amounts are whole numbers in santim: `25000` = 250.00 ETB.
Errors always look like `{ "error": { "code": "...", "message": "...", "request_id": "..." } }`.

Example (PowerShell, after loading the demo data):
```
$r = Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/auth/login -ContentType "application/json" -Body '{"email":"seed.abel@example.com","password":"StrongPass123"}'
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/transfers -ContentType "application/json" `
  -Headers @{ Authorization = "Bearer $($r.access_token)"; "Idempotency-Key" = [guid]::NewGuid().ToString() } `
  -Body '{"receiver_wallet_id":"b0000000-0000-0000-0000-000000000002","amount_minor":25000,"currency":"ETB"}'
```
Send the same request again with the same `Idempotency-Key` and you get the same transfer back
(header `Idempotent-Replayed: true`) without moving money twice.

## Key design decisions (details in `docs/decisions.md`)
- **Money:** `BIGINT` santim, never floating point.
- **Balance:** a cached `balance_minor`, updated in the same transaction as the ledger entries. `docs/reconcile.sql` checks it against the ledger (0 rows = OK).
- **Ledger:** double-entry, append-only. Database triggers refuse UPDATE, DELETE and TRUNCATE. Corrections would be reversal transactions.
- **Atomicity:** transfer, debit, credit, ledger entries, audit event and idempotency result commit in one transaction.
- **Concurrency:** `SELECT ... FOR UPDATE` on both wallets, always in id order (no deadlocks), plus a database `CHECK` that stops a negative balance.
- **Idempotency:** `Idempotency-Key` is claimed first inside the transaction, with `UNIQUE (user_id, idempotency_key)` in PostgreSQL. The same key with a different request gives `409`.
- **Funding:** the SYSTEM wallet ("bank") creates test money through the ledger. The endpoint exists only when `APP_ENV=development`.
- **Security:** bcrypt, JWT (HS256, 15 minutes, claims `sub`, `iss`, `iat`, `exp`), ownership checks, parameterized SQL, 1 MB body limit, rate limiting (120 per minute, 20 for register and login), secrets only in `.env`, no passwords or tokens in logs.
- **Traceability:** every response has an `X-Request-ID`. Transfers are linked to their reference and request ID in `audit_events`.

## Verify the books
```
docker compose exec -T db psql -U payment_user -d mini_payment < docs/reconcile.sql
```
Zero rows means every wallet's saved balance equals the sum of its ledger entries.

## Project structure
```
cmd/api/                  program entry point
internal/bootstrap/       wires everything together
internal/config/          environment settings
internal/domain/          money, wallet, transfer and ledger rules
internal/app/             use cases (auth, wallet, transfer)
internal/repository/      PostgreSQL code
internal/transport/http/  routes, handlers, middleware
internal/observability/   structured logging
migrations/               database schema (8 migrations)
seeds/                    demo data
tests/                    integration tests and helpers
docs/                     OpenAPI, ERD, architecture, decisions, Postman
```

## More documentation
- Requirements checklist: `docs/requirements.md`
- Design decisions: `docs/decisions.md`
- Limitations: `docs/limitations.md`
- Technical review answers: `docs/review-answers.md`
- Test results: `docs/test-results.txt`

## Security limitations
- Rate limit counters live in memory (one server only). A real system needs shared counters, such as Redis.
- JWT has no refresh tokens or revocation. A stolen token works until it expires.
- No email verification, MFA or account lockout.
- The JWT secret is one shared key from the environment. Real systems use a secrets manager and key rotation.
- No TLS in this project. Run behind HTTPS in any real setting.
- Idempotency records are never deleted.

## Not covered (simulation scope)
Real bank or payment-rail integration, merchant settlement, cash-out, FX, production
KYC/AML, fraud detection, regulatory reporting, formal audit and retention rules, and
any frontend or mobile app. Before real money could be handled, all of these, plus
a security review, penetration testing and operational monitoring, would be required.