-- Demo data for local use only (fake money). Password for both users: StrongPass123
DO $$
DECLARE
    abel_id  CONSTANT uuid := 'a0000000-0000-0000-0000-000000000001';
    sara_id  CONSTANT uuid := 'a0000000-0000-0000-0000-000000000002';
    abel_w   CONSTANT uuid := 'b0000000-0000-0000-0000-000000000001';
    sara_w   CONSTANT uuid := 'b0000000-0000-0000-0000-000000000002';
    sys_w    CONSTANT uuid := '00000000-0000-0000-0000-000000000001';
    hash     CONSTANT text := '$2b$10$S79S4ZSk8V4CpaNxH7AXm.S3zhmM..yqWxFkIx/WeAzyhoPbN.p96';
    tx_id    uuid;
BEGIN
    IF EXISTS (SELECT 1 FROM users WHERE id = abel_id) THEN
        RAISE NOTICE 'Seed data already loaded';
        RETURN;
    END IF;

    INSERT INTO users (id, email, password_hash) VALUES
        (abel_id, 'seed.abel@example.com', hash),
        (sara_id, 'seed.sara@example.com', hash);

    INSERT INTO wallets (id, user_id, wallet_type, currency) VALUES
        (abel_w, abel_id, 'USER', 'ETB'),
        (sara_w, sara_id, 'USER', 'ETB');

    -- Fund Abel with 1,000.00 ETB through the ledger (system wallet -> Abel)
    INSERT INTO ledger_transactions (type) VALUES ('FUNDING') RETURNING id INTO tx_id;
    INSERT INTO ledger_entries (ledger_transaction_id, wallet_id, amount_minor, currency) VALUES
        (tx_id, sys_w, -100000, 'ETB'),
        (tx_id, abel_w, 100000, 'ETB');
    UPDATE wallets SET balance_minor = balance_minor - 100000 WHERE id = sys_w;
    UPDATE wallets SET balance_minor = balance_minor + 100000 WHERE id = abel_w;
END $$;