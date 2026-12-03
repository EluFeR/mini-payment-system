package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

type TransferRepo struct {
	pool *pgxpool.Pool
}

func NewTransferRepo(pool *pgxpool.Pool) *TransferRepo {
	return &TransferRepo{pool: pool}
}

// ListForUser returns transfers the user SENT or RECEIVED, newest first.
// Sorting by (created_at, id) makes the order stable even when two transfers
// have exactly the same time.
// "cursor" = where the previous page ended (nil for the first page).
func (r *TransferRepo) ListForUser(ctx context.Context, userID string, cursor *domain.TransferCursor, limit int) ([]domain.Transfer, error) {
	var cursorTime *time.Time
	var cursorID *string
	if cursor != nil {
		cursorTime = &cursor.CreatedAt
		cursorID = &cursor.ID
	}

	rows, err := r.pool.Query(ctx,
		`SELECT t.id::text, t.reference, t.sender_wallet_id::text, t.receiver_wallet_id::text,
		        t.amount_minor, t.currency, t.status, t.created_at,
		        CASE WHEN sw.user_id = $1::uuid THEN 'SENT' ELSE 'RECEIVED' END
		 FROM transfers t
		 JOIN wallets sw ON sw.id = t.sender_wallet_id
		 JOIN wallets rw ON rw.id = t.receiver_wallet_id
		 WHERE (sw.user_id = $1::uuid OR rw.user_id = $1::uuid)
		   AND ($2::timestamptz IS NULL OR (t.created_at, t.id) < ($2::timestamptz, $3::uuid))
		 ORDER BY t.created_at DESC, t.id DESC
		 LIMIT $4`,
		userID, cursorTime, cursorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.Transfer{}
	for rows.Next() {
		var t domain.Transfer
		if err := rows.Scan(&t.ID, &t.Reference, &t.SenderWalletID, &t.ReceiverWalletID,
			&t.AmountMinor, &t.Currency, &t.Status, &t.CreatedAt, &t.Direction); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}