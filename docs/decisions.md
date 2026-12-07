# Design Decisions

## 1. Project Scope

This project is a simulation of an internal digital-wallet payment service.

Users can register, log in, access their wallets, transfer simulated funds to other users, and view transaction history.

The system uses fake money only. It does not connect to real banks, payment networks, or production customer accounts.

## 2. Money Representation

- Money is stored as whole numbers in the smallest unit, santim.
- 100.50 ETB is stored as 10050.
- PostgreSQL data type: BIGINT.
- Go data type: int64.
- Floating-point types are not used for money because they can introduce rounding errors.

## 3. Currency

- The initial supported currency is ETB.
- Transfers are allowed only between wallets using the same currency.

## 4. Wallets and Balances

- Each registered user receives one default wallet after registration.
- Wallets have ACTIVE or BLOCKED status.
- Each wallet has a balance_minor column.
- The saved wallet balance is a transactionally maintained cached balance.
- Every successful money movement is also recorded in the ledger.
- Wallet balance changes and ledger postings happen in the same database transaction.
- A reconciliation check (docs/reconcile.sql) compares the saved wallet balance with the sum of its ledger entries.
- The system wallet is the only wallet allowed to have a negative balance. It has the fixed ID `00000000-0000-0000-0000-000000000001`.

## 5. Ledger

- The system uses double-entry accounting for completed transfers.
- Every completed transfer creates one ledger transaction.
- Each transfer creates at least two ledger entries:
  - A negative entry for the sender.
  - A positive entry for the receiver.
- The entries must balance to zero.
- Entries in the same ledger transaction must use the same currency.
- Simulated funding is also recorded in the ledger using a system wallet.
- Posted ledger entries are append-only.
- Corrections must use reversal or compensating transactions instead of changing old entries.

## 6. Authentication and Security

- Email is used as the login identifier.
- Passwords are hashed using bcrypt.
- Plain-text passwords are never stored.
- JWT (HS256) is used for authentication, with claims sub, iss, iat and exp.
- Tokens expire after 15 minutes.
- The JWT signing secret is loaded from environment configuration.
- Authenticated endpoints are protected by middleware.
- Users can access only their own private wallet and transaction information.

## 7. Transfers

- Transfers must have a positive amount.
- Both sender and receiver wallets must be ACTIVE.
- A user cannot send money to their own wallet.
- The sender must have sufficient available balance.
- Sender and receiver currencies must match.
- Every transfer receives a unique reference.
- Transfer statuses are COMPLETED and FAILED.
- Only completed transfers create ledger postings.
- Failed attempts do not change wallet balances or create ledger postings.
- The sender is always the caller's own wallet (taken from the token). The request only names the receiver.
- Rejected attempts are not stored in the transfers table. They are recorded in audit_events with outcome FAILED:<CODE>, with no balance or ledger change.
- A transfer to the system wallet is answered with NOT_FOUND.

## 8. Atomicity and Concurrency

- A successful transfer is processed inside one PostgreSQL database transaction.
- The transfer record, sender debit, receiver credit, ledger postings, and idempotency outcome must commit together.
- Both wallets are locked during a transfer (SELECT ... FOR UPDATE).
- Wallets are locked in a consistent order (ORDER BY id) to prevent deadlocks.
- A wallet must never become negative due to concurrent requests. A database CHECK constraint is a second safety net.
- Isolation level: PostgreSQL's default READ COMMITTED. Correctness comes from explicit row locks and database constraints.
- Concurrent transfer attempts are tested (50 simultaneous transfers, and opposite transfers for deadlocks).

## 9. Idempotency

- Every transfer request must include an Idempotency-Key.
- The key is stored with the authenticated user's ID and request hash.
- Repeating the same key with the same request returns the original result without transferring money again.
- Reusing the same key with a different request payload returns a conflict.
- PostgreSQL enforces uniqueness within the user's scope.
- The key is claimed as the FIRST step inside the transfer transaction, using INSERT ... ON CONFLICT DO NOTHING on UNIQUE (user_id, idempotency_key).
- Two identical requests at the same moment: the second waits for the first, then receives the saved answer.
- The request fingerprint is SHA-256 of receiver wallet, amount and currency.
- Only successful transfers save the key. A rejected attempt moved no money, so retrying it is safe.
- The saved answer is committed in the same transaction as the money movement.
- A replay returns the original answer with status 201 and the header Idempotent-Replayed: true.
- Limitation: idempotency records do not expire. A real system would delete old ones.

## 10. Failed Transfers and Errors

The system uses stable error codes:

- INVALID_AMOUNT
- INSUFFICIENT_FUNDS
- WALLET_BLOCKED
- IDEMPOTENCY_CONFLICT
- CURRENCY_MISMATCH
- SELF_TRANSFER_NOT_ALLOWED

Failed business attempts are recorded separately from successful financial postings.

A failed attempt must not change wallet balances or create ledger postings.

Database errors must roll back the database transaction.

## 11. Simulated Funding

- Test users receive simulated funds through seed data (seeds/seed.sql) or a protected development-only funding endpoint.
- Funding is never available as an unrestricted public customer endpoint.
- Funding operations must also create balanced ledger postings.
- The development-only funding endpoint is not registered outside development, and the service refuses too.

## 12. Technology Stack

| Component | Technology |
|---|---|
| Programming Language | Go |
| HTTP | Standard Library net/http |
| Database | PostgreSQL |
| Database Access | pgx |
| Authentication | JWT |
| Password Hashing | bcrypt |
| Local Environment | Docker Compose |
| Testing | Go testing package |
| API Testing | Postman |
| API Documentation | OpenAPI |

## 13. Important Financial Rules

1. Money must never be represented using floating-point types.
2. A user wallet must never have a negative balance.
3. A completed transfer must have balanced ledger entries.
4. A transfer must either complete fully or make no financial changes.
5. Repeated transfer requests must not cause duplicate payments.
6. Posted ledger entries must not be modified or deleted.
7. All financial operations must be traceable.

## 14. Ledger protection

- Database triggers refuse UPDATE, DELETE and TRUNCATE on ledger_transactions and ledger_entries.
- Corrections must be new reversal transactions.

## 15. Rate limiting and limits

- In-memory limiter per IP address (the real connection address, not X-Forwarded-For, which can be faked).
- 120 requests per minute for everything, 20 per minute for register and login.
- Set with RATE_LIMIT_PER_MINUTE and AUTH_RATE_LIMIT_PER_MINUTE.
- Request body limit: 1 MB. Server timeouts are set.
- Limitation: counters live in one program's memory. Several servers would need shared counters (for example Redis).