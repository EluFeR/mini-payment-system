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
}

// TransferCursor is the "bookmark" for pagination.
type TransferCursor struct {
	CreatedAt time.Time
	ID        string
}