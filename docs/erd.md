
# Entity Relationship Diagram

This diagram describes the database structure of the Mini Payment System.

```mermaid
erDiagram
    USERS ||--o| WALLETS : owns
    WALLETS ||--o{ TRANSFERS : sends
    WALLETS ||--o{ TRANSFERS : receives
    TRANSFERS ||--o| LEDGER_TRANSACTIONS : creates
    LEDGER_TRANSACTIONS ||--|{ LEDGER_ENTRIES : contains
    WALLETS ||--o{ LEDGER_ENTRIES : records
    USERS ||--o{ IDEMPOTENCY_RECORDS : makes
    USERS ||--o{ AUDIT_EVENTS : performs

    USERS {
        uuid id PK
        text email UK
        text password_hash
        text status
        timestamptz created_at
    }

    WALLETS {
        uuid id PK
        uuid user_id FK
        text wallet_type
        text currency
        text status
        bigint balance_minor
        timestamptz created_at
    }

    TRANSFERS {
        uuid id PK
        text reference UK
        uuid sender_wallet_id FK
        uuid receiver_wallet_id FK
        bigint amount_minor
        text currency
        text status
        timestamptz created_at
    }

    LEDGER_TRANSACTIONS {
        uuid id PK
        uuid transfer_id FK
        text type
        timestamptz posted_at
    }

    LEDGER_ENTRIES {
        uuid id PK
        uuid ledger_transaction_id FK
        uuid wallet_id FK
        bigint amount_minor
        text currency
        timestamptz created_at
    }

    IDEMPOTENCY_RECORDS {
        uuid id PK
        uuid user_id FK
        text idempotency_key
        text request_hash
        int response_status
        jsonb response_body
        timestamptz created_at
    }

    AUDIT_EVENTS {
        uuid id PK
        uuid actor_user_id FK
        text action
        text reference
        text outcome
        text request_id
        timestamptz created_at
    }
```

## Database Rules

1. Each registered user receives one default wallet.
2. A normal user wallet belongs to one user.
3. The system wallet is used for simulated funding and does not belong to a registered user.
4. Wallet currency is initially ETB.
5. Transfer amounts must be positive.
6. A user cannot transfer money to their own wallet.
7. Each completed transfer creates one ledger transaction.
8. Each ledger transaction contains at least two ledger entries.
9. Ledger entries must balance to zero for each transaction.
10. Ledger entries must use the same currency within a transaction.
11. Posted ledger entries cannot be updated or deleted through application APIs.
12. Idempotency keys must be unique within each user's scope.
13. Wallet balances must never become negative.

## Important Notes

- `WALLETS.user_id` is nullable for the system wallet.
- A unique constraint on non-null `user_id` values ensures one normal wallet per user.
- `LEDGER_TRANSACTIONS.transfer_id` is nullable because funding transactions are not ordinary user-to-user transfers.
- `LEDGER_TRANSACTIONS.type` distinguishes TRANSFER and FUNDING.
- Failed transfers do not create ledger postings.
