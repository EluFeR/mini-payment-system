package httptransport

import (
	"time"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

type walletDTO struct {
	ID       string `json:"id"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

type walletsResponse struct {
	Wallets []walletDTO `json:"wallets"`
}

type balanceResponse struct {
	WalletID     string `json:"wallet_id"`
	BalanceMinor int64  `json:"balance_minor"`
	Currency     string `json:"currency"`
}

type fundRequest struct {
	AmountMinor int64 `json:"amount_minor"`
}

type transferItemDTO struct {
	ID          string    `json:"id"`
	Reference   string    `json:"reference"`
	Direction   string    `json:"direction"`
	AmountMinor int64     `json:"amount_minor"`
	Currency    string    `json:"currency"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type transfersPageResponse struct {
	Items      []transferItemDTO `json:"items"`
	NextCursor *string           `json:"next_cursor"` // null when there are no more pages
}

func toTransferItemDTO(t domain.Transfer) transferItemDTO {
	return transferItemDTO{
		ID:          t.ID,
		Reference:   t.Reference,
		Direction:   t.Direction,
		AmountMinor: t.AmountMinor,
		Currency:    t.Currency,
		Status:      t.Status,
		CreatedAt:   t.CreatedAt.UTC(),
	}
}

type createTransferRequest struct {
	ReceiverWalletID string `json:"receiver_wallet_id"`
	AmountMinor      int64  `json:"amount_minor"`
	Currency         string `json:"currency"`
}

// transferDTO is the full shape returned by "create" and "get one".
type transferDTO struct {
	ID               string    `json:"id"`
	Reference        string    `json:"reference"`
	SenderWalletID   string    `json:"sender_wallet_id"`
	ReceiverWalletID string    `json:"receiver_wallet_id"`
	AmountMinor      int64     `json:"amount_minor"`
	Currency         string    `json:"currency"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

func toTransferDTO(t domain.Transfer) transferDTO {
	return transferDTO{
		ID:               t.ID,
		Reference:        t.Reference,
		SenderWalletID:   t.SenderWalletID,
		ReceiverWalletID: t.ReceiverWalletID,
		AmountMinor:      t.AmountMinor,
		Currency:         t.Currency,
		Status:           t.Status,
		CreatedAt:        t.CreatedAt.UTC(),
	}
}
