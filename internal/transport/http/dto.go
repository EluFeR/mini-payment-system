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
