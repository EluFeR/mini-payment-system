package domain

import "time"

const (
	TransferCompleted = "COMPLETED"
	TransferFailed    = "FAILED"

	DirectionSent     = "SENT"
	DirectionReceived = "RECEIVED"
)

type Transfer struct {
	ID               string
	Reference        string
	SenderWalletID   string
	ReceiverWalletID string
	AmountMinor      int64
	Currency         string
	Status           string
	CreatedAt        time.Time
	Direction        string // SENT or RECEIVED, from the point of view of the user asking

	// Owners of the two wallets (used to check who may see this transfer)
	SenderUserID   string
	ReceiverUserID string
}

// TransferCursor is the "bookmark" for pagination.
type TransferCursor struct {
	CreatedAt time.Time
	ID        string
}

// DirectionFor tells if the user took part in this transfer.
// Returns (SENT or RECEIVED, true) for the sender or receiver, and ("", false) for anyone else.
func (t Transfer) DirectionFor(userID string) (string, bool) {
	if userID == "" {
		return "", false
	}
	if t.SenderUserID == userID {
		return DirectionSent, true
	}
	if t.ReceiverUserID == userID {
		return DirectionReceived, true
	}
	return "", false
}

// CheckTransfer is the heart of the money rules. It is pure Go: no database, no HTTP.
// The checks run in this order, so the first problem found is the one reported.
func CheckTransfer(sender, receiver Wallet, amount Money, currency string) error {
	if sender.ID == receiver.ID {
		return ErrSelfTransfer
	}
	// Nobody may send money to the "bank" wallet. We answer "not found" so we don't reveal it.
	if receiver.IsSystem() || sender.IsSystem() {
		return ErrNotFound
	}
	if !sender.IsActive() || !receiver.IsActive() {
		return ErrWalletBlocked
	}
	if sender.Currency != receiver.Currency || currency != sender.Currency {
		return ErrCurrencyMismatch
	}
	if sender.BalanceMinor < amount.Minor() {
		return ErrInsufficientFunds
	}
	return nil
}
