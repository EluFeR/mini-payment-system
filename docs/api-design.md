# API Design

Base URL: `http://localhost:8080`
All data is JSON. All money amounts are whole numbers in santim
(`10000` = 100.00 ETB). The full contract is in `docs/openapi.yaml`.

## 1. Authentication
- Register and login are public.
- Every other endpoint (except health) needs this header:
  `Authorization: Bearer <token>`
- Token type: JWT (HS256), expires after 15 minutes. Claims: `sub` (user id), `iss`, `iat`, `exp`.
- A missing, wrong or expired token returns `401 UNAUTHORIZED`.

## 2. Error format
Every error uses the same shape:

```json
{
  "error": {
    "code": "INSUFFICIENT_FUNDS",
    "message": "Wallet balance is too low",
    "request_id": "5f1c2a9e"
  }
}
```

### Error codes

| HTTP | Code | Meaning |
|---|---|---|
| 400 | VALIDATION_ERROR | A field is missing or in the wrong format |
| 400 | INVALID_AMOUNT | Amount is zero, negative or not a whole number |
| 400 | IDEMPOTENCY_KEY_REQUIRED | The Idempotency-Key header is missing |
| 401 | UNAUTHORIZED | Missing, invalid or expired token |
| 401 | INVALID_CREDENTIALS | Wrong email or password |
| 403 | FORBIDDEN | The resource belongs to someone else |
| 404 | NOT_FOUND | Resource does not exist (for transfers: unknown receiver wallet) |
| 409 | EMAIL_ALREADY_USED | Email is already registered |
| 409 | IDEMPOTENCY_CONFLICT | Same key was used with a different request |
| 422 | INSUFFICIENT_FUNDS | Not enough balance |
| 422 | WALLET_BLOCKED | Sender or receiver wallet is BLOCKED |
| 422 | CURRENCY_MISMATCH | The two wallets use different currencies |
| 422 | SELF_TRANSFER_NOT_ALLOWED | Sender and receiver are the same wallet |
| 429 | RATE_LIMITED | Too many requests |
| 500 | INTERNAL_ERROR | Unexpected problem (no private details are shown) |

## 3. Validation rules
- Email: valid format, unique.
- Password: 8 to 72 characters.
- `amount_minor`: whole number greater than 0.
- `currency`: must be `ETB`.
- `receiver_wallet_id`: valid UUID of an existing wallet.
- Idempotency-Key: required, 1 to 100 visible characters, no spaces.
- Request body size is limited to 1 MB.

## 4. Pagination (transfer history)
`GET /api/v1/transfers?limit=20&cursor=<value>`

- Newest first. Sorted by `created_at` then `id`, so the order is stable.
- `limit`: default 20, minimum 1, maximum 100.
- `cursor`: leave empty for the first page. For the next page, send the
  `next_cursor` value from the previous response.
- When `next_cursor` is `null`, there are no more pages.

## 5. Idempotency (safe retries)
`POST /api/v1/transfers` needs the header `Idempotency-Key: <unique value>`.

| Situation | Result |
|---|---|
| New key | Transfer is created, `201` |
| Same key, same body | The original result is returned with `201` and the header `Idempotent-Replayed: true`. No new transfer. |
| Same key, different body | `409 IDEMPOTENCY_CONFLICT` |
| Missing key | `400 IDEMPOTENCY_KEY_REQUIRED` |

- The key is unique per user and enforced by PostgreSQL (`UNIQUE (user_id, idempotency_key)`).
- Only successful transfers keep the key. A rejected attempt moved no money, so retrying it is safe.

## 6. Endpoints with examples

### POST /api/v1/auth/register
Request:
```json
{ "email": "abel@example.com", "password": "StrongPass123" }
```
Response `201`:
```json
{
  "user": { "id": "u-1111", "email": "abel@example.com" },
  "wallet": { "id": "w-1111", "currency": "ETB", "status": "ACTIVE" }
}
```

### POST /api/v1/auth/login
Request:
```json
{ "email": "abel@example.com", "password": "StrongPass123" }
```
Response `200`:
```json
{
  "access_token": "eyJhbGciOi...",
  "token_type": "Bearer",
  "expires_in": 900
}
```

### GET /api/v1/me
Response `200`:
```json
{ "id": "u-1111", "email": "abel@example.com", "status": "ACTIVE" }
```

### GET /api/v1/wallets
Response `200`:
```json
{
  "wallets": [
    { "id": "w-1111", "currency": "ETB", "status": "ACTIVE" }
  ]
}
```

### GET /api/v1/wallets/{id}/balance
Response `200`:
```json
{ "wallet_id": "w-1111", "balance_minor": 100000, "currency": "ETB" }
```
Errors: `400 VALIDATION_ERROR` (bad id), `403 FORBIDDEN` (not your wallet), `404 NOT_FOUND`.

### POST /api/v1/dev/fund (development only)
Only exists when `APP_ENV=development`. Gives test money to the caller's own wallet.
The money comes from the SYSTEM wallet and is recorded in the ledger as FUNDING.
It does not appear in transfer history.

Request:
```json
{ "amount_minor": 100000 }
```
Response `200`:
```json
{ "wallet_id": "w-1111", "balance_minor": 100000, "currency": "ETB" }
```

### POST /api/v1/transfers
Headers: `Authorization: Bearer <token>` and `Idempotency-Key: 7c9e6679-...`

The sender is always the caller's own wallet. The request only names the receiver.

Request:
```json
{
  "receiver_wallet_id": "w-2222",
  "amount_minor": 10000,
  "currency": "ETB"
}
```
Response `201`:
```json
{
  "id": "t-9999",
  "reference": "TRF-20261130-9F3A1C07B2",
  "sender_wallet_id": "w-1111",
  "receiver_wallet_id": "w-2222",
  "amount_minor": 10000,
  "currency": "ETB",
  "status": "COMPLETED",
  "created_at": "2026-11-30T10:15:00Z"
}
```
Errors: 400, 404 (unknown receiver wallet), 409, 422, 429 (see the error table above).

### GET /api/v1/transfers
Response `200`:
```json
{
  "items": [
    {
      "id": "t-9999",
      "reference": "TRF-20261130-9F3A1C07B2",
      "direction": "SENT",
      "amount_minor": 10000,
      "currency": "ETB",
      "status": "COMPLETED",
      "created_at": "2026-11-30T10:15:00Z"
    }
  ],
  "next_cursor": null
}
```

### GET /api/v1/transfers/{id}
Same shape as the create response. Only the sender or receiver can see it.
Errors: `400 VALIDATION_ERROR`, `403 FORBIDDEN`, `404 NOT_FOUND`.

### GET /healthz
Response `200`: `{ "status": "ok" }`

### GET /readyz
Response `200`: `{ "status": "ready" }`
Response `503`: `{ "status": "database_unavailable" }`

## 7. Transfer statuses
- `COMPLETED`: money moved and ledger entries saved (stored only after a
  successful commit).
- `FAILED`: a rejected attempt. Nothing was moved. Rejected attempts are not stored
  in the `transfers` table. They are recorded in `audit_events` with outcome `FAILED:<CODE>`.

## 8. Security notes
- Token expires in 15 minutes and is signed with HS256.
- The signing secret is read from the environment (`JWT_SECRET`, at least 16 characters).
- Rate limiting: 120 requests per minute per IP, and 20 per minute for register and login.
- Every response has an `X-Request-ID` header. A safe caller-supplied ID is kept.
- Limitations: this is a simulation, with no real KYC, fraud checks, refresh tokens or token revocation.

## 9. Rate limiting and limits
- Over the limit: `429 RATE_LIMITED` with a `Retry-After` header (seconds).
- Register and login: 20 requests per minute per IP. Everything else: 120 per minute per IP.
- Request body: 1 MB maximum.
- Counters are kept in memory, so they work for one server only.