-- The "bank" wallet used for simulated funding (Day 3).
-- It has a fixed ID so the program always knows where to find it.
INSERT INTO wallets (id, user_id, wallet_type, currency, status, balance_minor)
VALUES ('00000000-0000-0000-0000-000000000001', NULL, 'SYSTEM', 'ETB', 'ACTIVE', 0);