# Requirements Checklist

This is a SIMULATION. Fake money only.
Tick a box when the item is finished and tested.

## 1. Users and login
- [ ] Register with a unique email
- [ ] Password is hashed (bcrypt), never stored as plain text
- [ ] Login returns a token with an expiry time
- [ ] Protected endpoints reject requests without a valid token
- [ ] `/me` returns only the logged-in user's own data

## 2. Wallets
- [ ] A default wallet is created at registration
- [ ] Wallet currency is ETB
- [ ] Wallet status: ACTIVE or BLOCKED
- [ ] Balance endpoint works and returns the currency
- [ ] Balance rule is documented (saved copy + ledger check)

## 3. Fake funding
- [ ] Seed data gives test users starting money
- [ ] Any funding endpoint only works when APP_ENV=development

## 4. Transfers
- [ ] Amount must be positive
- [ ] Sender and receiver wallets must both be ACTIVE
- [ ] Currencies must match
- [ ] Sender must have enough balance
- [ ] Sending to yourself is rejected
- [ ] Each transfer gets a unique reference
- [ ] Debit and credit happen together or not at all

## 5. History
- [ ] Shows transfers sent AND received
- [ ] Newest first, with pagination
- [ ] Transfer details only visible to the two people involved

## 6. Ledger (money records)
- [ ] Every transfer creates 2 entries (debit and credit)
- [ ] The two entries add up to zero
- [ ] Entries are never updated or deleted
- [ ] Money uses whole numbers (santim), never decimals
- [ ] Reconciliation check: wallet balance equals sum of ledger entries

## 7. Safety when many requests arrive
- [ ] Everything saved in ONE database transaction
- [ ] Wallet can never go below zero
- [ ] Concurrency test with many simultaneous transfers

## 8. Idempotency (safe retries)
- [ ] `Idempotency-Key` header is required on transfers
- [ ] Same key + same request returns the original result
- [ ] Same key + different request returns 409 IDEMPOTENCY_CONFLICT
- [ ] Rule is enforced by a UNIQUE constraint in PostgreSQL

## 9. Errors
- [ ] INVALID_AMOUNT
- [ ] INSUFFICIENT_FUNDS
- [ ] WALLET_BLOCKED
- [ ] IDEMPOTENCY_CONFLICT
- [ ] CURRENCY_MISMATCH

## 10. Security and tracking
- [ ] SQL uses parameters (no text joining)
- [ ] Ownership check on every wallet and transfer endpoint
- [ ] Secrets only in .env (not committed)
- [ ] Passwords and tokens never written to logs
- [ ] Every request has a request ID in logs
- [ ] /healthz and /readyz work
- [ ] Rate limiting and token expiry are documented

## 11. Delivery
- [ ] Go code with clear structure
- [ ] Migrations and seed data
- [ ] Docker Compose
- [ ] .env.example
- [ ] Unit and integration tests
- [ ] OpenAPI file
- [ ] ERD and architecture diagram
- [ ] README (setup, tests, API usage)
- [ ] Postman collection
- [ ] Meaningful Git commits
- [ ] Demo: 2 users, success, failure, retry, concurrent requests
- [ ] "Simulation only / not for real money" statement

## Out of scope (do NOT build)
Real banks, payment systems, merchant settlement, cash-out, currency
exchange, real KYC/AML, fraud detection, website or mobile app.