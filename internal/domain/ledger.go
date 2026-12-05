package domain

// ErrLedgerUnbalanced means a programming mistake: the entries do not add up to zero.
var ErrLedgerUnbalanced = &Error{"LEDGER_UNBALANCED", "Ledger entries do not balance"}

// LedgerEntry is one line in the ledger.
// AmountMinor is SIGNED: negative = money left the wallet, positive = money arrived.
type LedgerEntry struct {
	WalletID    string
	AmountMinor int64
	Currency    string
}

// ValidateBalanced is the double-entry rule:
// at least 2 entries, same currency, and the total is exactly zero.
func ValidateBalanced(entries []LedgerEntry) error {
	if len(entries) < 2 {
		return ErrLedgerUnbalanced
	}
	var sum int64
	for _, e := range entries {
		if e.AmountMinor == 0 || e.Currency != entries[0].Currency {
			return ErrLedgerUnbalanced
		}
		sum += e.AmountMinor
	}
	if sum != 0 {
		return ErrLedgerUnbalanced
	}
	return nil
}
