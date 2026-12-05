-- Returns a row for every wallet whose saved balance does NOT match the ledger.
-- ZERO rows = everything matches.
SELECT w.id,
       w.wallet_type,
       w.balance_minor                      AS saved_balance,
       COALESCE(SUM(e.amount_minor), 0)     AS ledger_total
FROM wallets w
LEFT JOIN ledger_entries e ON e.wallet_id = w.id
GROUP BY w.id, w.wallet_type, w.balance_minor
HAVING w.balance_minor <> COALESCE(SUM(e.amount_minor), 0);