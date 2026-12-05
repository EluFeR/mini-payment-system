package domain

import "time"

const (
	WalletActive  = "ACTIVE"
	WalletBlocked = "BLOCKED"

	WalletTypeUser   = "USER"
	WalletTypeSystem = "SYSTEM"

	// SystemWalletID is the fixed ID of the "bank" wallet created by migration 0007.
	SystemWalletID = "00000000-0000-0000-0000-000000000001"
)

type Wallet struct {
	ID           string
	UserID       string // empty for the system wallet
	Type         string // USER or SYSTEM
	Currency     string
	Status       string
	BalanceMinor int64
	CreatedAt    time.Time
}

func (w Wallet) IsActive() bool { return w.Status == WalletActive }
func (w Wallet) IsSystem() bool { return w.Type == WalletTypeSystem }
