CREATE TABLE ledger_transactions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Empty for FUNDING (it is not a user-to-user transfer)
    transfer_id UUID REFERENCES transfers(id) ON DELETE RESTRICT,
    type        TEXT NOT NULL CHECK (type IN ('TRANSFER', 'FUNDING', 'REVERSAL')),
    posted_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE ledger_entries (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ledger_transaction_id UUID NOT NULL REFERENCES ledger_transactions(id) ON DELETE RESTRICT,
    wallet_id             UUID NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    amount_minor          BIGINT NOT NULL CHECK (amount_minor <> 0),
    currency              TEXT NOT NULL,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ledger_entries_wallet ON ledger_entries(wallet_id);
CREATE INDEX idx_ledger_entries_tx     ON ledger_entries(ledger_transaction_id);