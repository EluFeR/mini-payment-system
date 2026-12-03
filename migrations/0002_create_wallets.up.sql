CREATE TABLE wallets (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Empty (NULL) for the system wallet. UNIQUE = one wallet per user.
    -- PostgreSQL allows many NULLs in a UNIQUE column, so this only
    -- limits real users.
    user_id       UUID UNIQUE REFERENCES users(id) ON DELETE RESTRICT,

    wallet_type   TEXT NOT NULL DEFAULT 'USER'
                  CHECK (wallet_type IN ('USER', 'SYSTEM')),
    currency      TEXT NOT NULL DEFAULT 'ETB',
    status        TEXT NOT NULL DEFAULT 'ACTIVE'
                  CHECK (status IN ('ACTIVE', 'BLOCKED')),
    balance_minor BIGINT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- A USER wallet must have an owner. A SYSTEM wallet must not.
    CONSTRAINT wallets_owner_rule CHECK (
        (wallet_type = 'USER'   AND user_id IS NOT NULL) OR
        (wallet_type = 'SYSTEM' AND user_id IS NULL)
    ),

    -- Only a USER wallet can never go below zero.
    -- The SYSTEM wallet goes negative when it creates test money.
    CONSTRAINT wallets_balance_rule CHECK (
        wallet_type = 'SYSTEM' OR balance_minor >= 0
    )
);