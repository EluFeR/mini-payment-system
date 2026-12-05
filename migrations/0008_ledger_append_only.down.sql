DROP TRIGGER IF EXISTS ledger_entries_no_change ON ledger_entries;
DROP TRIGGER IF EXISTS ledger_transactions_no_change ON ledger_transactions;
DROP TRIGGER IF EXISTS ledger_entries_no_truncate ON ledger_entries;
DROP TRIGGER IF EXISTS ledger_transactions_no_truncate ON ledger_transactions;
DROP FUNCTION IF EXISTS forbid_ledger_change();