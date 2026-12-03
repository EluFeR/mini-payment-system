CREATE TABLE transfers (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reference          TEXT NOT NULL UNIQUE,
    sender_wallet_id   UUID NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    receiver_wallet_id UUID NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    amount_minor       BIGINT NOT NULL CHECK (amount_minor > 0),
    currency           TEXT NOT NULL,
    status             TEXT NOT NULL CHECK (status IN ('COMPLETED', 'FAILED')),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (sender_wallet_id <> receiver_wallet_id)
);

CREATE INDEX idx_transfers_sender   ON transfers(sender_wallet_id, created_at DESC, id DESC);
CREATE INDEX idx_transfers_receiver ON transfers(receiver_wallet_id, created_at DESC, id DESC);