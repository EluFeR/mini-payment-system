package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

type TransferRepo struct {
	pool *pgxpool.Pool
}

func NewTransferRepo(pool *pgxpool.Pool) *TransferRepo {
	return &TransferRepo{pool: pool}
}

// newReference makes a unique reference like TRF-20261204-9F3A1C07B2
func newReference() string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return "TRF-" + time.Now().UTC().Format("20060102") + "-" + strings.ToUpper(hex.EncodeToString(b))
}

// storedTransfer is the saved copy of the answer, kept in idempotency_records.
// A replay returns exactly this.
type storedTransfer struct {
	ID               string    `json:"id"`
	Reference        string    `json:"reference"`
	SenderWalletID   string    `json:"sender_wallet_id"`
	ReceiverWalletID string    `json:"receiver_wallet_id"`
	AmountMinor      int64     `json:"amount_minor"`
	Currency         string    `json:"currency"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

func (s storedTransfer) toDomain() domain.Transfer {
	return domain.Transfer{
		ID:               s.ID,
		Reference:        s.Reference,
		SenderWalletID:   s.SenderWalletID,
		ReceiverWalletID: s.ReceiverWalletID,
		AmountMinor:      s.AmountMinor,
		Currency:         s.Currency,
		Status:           s.Status,
		CreatedAt:        s.CreatedAt,
		Direction:        domain.DirectionSent,
	}
}

// Create moves money from the user's own wallet to the receiver wallet.
// EVERYTHING below happens in ONE database transaction. If any step fails,
// the deferred Rollback cancels all of it, including the idempotency record.
//
// The returned bool is "replayed": true means this was a repeat of an earlier
// request and NO new money moved.
func (r *TransferRepo) Create(ctx context.Context, userID, receiverWalletID string, amount domain.Money,
	currency, requestID, idempotencyKey, requestHash string) (domain.Transfer, bool, error) {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Transfer{}, false, err
	}
	defer tx.Rollback(ctx) // does nothing after a successful Commit

	// STEP 0: idempotency. Try to claim the key.
	// UNIQUE (user_id, idempotency_key) in PostgreSQL decides who is first.
	// If another request is claiming the same key right now, PostgreSQL makes us
	// WAIT here until that request commits or cancels.
	var recordID string
	err = tx.QueryRow(ctx,
		`INSERT INTO idempotency_records (user_id, idempotency_key, request_hash)
		 VALUES ($1::uuid, $2, $3)
		 ON CONFLICT (user_id, idempotency_key) DO NOTHING
		 RETURNING id::text`,
		userID, idempotencyKey, requestHash).Scan(&recordID)

	if errors.Is(err, pgx.ErrNoRows) {
		// The key already existed. Is this the same request, or a different one?
		var storedHash string
		var body []byte
		err = tx.QueryRow(ctx,
			`SELECT request_hash, response_body
			 FROM idempotency_records
			 WHERE user_id = $1::uuid AND idempotency_key = $2`,
			userID, idempotencyKey).Scan(&storedHash, &body)
		if err != nil {
			return domain.Transfer{}, false, err
		}
		if storedHash != requestHash {
			return domain.Transfer{}, false, domain.ErrIdempotencyConflict
		}
		var saved storedTransfer
		if len(body) == 0 || json.Unmarshal(body, &saved) != nil {
			return domain.Transfer{}, false, errors.New("idempotency record has no saved result")
		}
		return saved.toDomain(), true, nil // replay: nothing changes
	}
	if err != nil {
		return domain.Transfer{}, false, err
	}

	// STEP 1: lock both wallets.
	// "ORDER BY id" = always lock in the same order, so two opposite transfers
	// (A to B and B to A at the same time) cannot deadlock.
	// Any other request that wants these wallets waits here until we commit,
	// and then sees the FRESH balance.
	rows, err := tx.Query(ctx,
		`SELECT `+walletColumns+` FROM wallets
		 WHERE user_id = $1::uuid OR id = $2::uuid
		 ORDER BY id
		 FOR UPDATE`,
		userID, receiverWalletID)
	if err != nil {
		return domain.Transfer{}, false, err
	}

	var sender, receiver domain.Wallet
	var haveSender, haveReceiver bool
	for rows.Next() {
		var w domain.Wallet
		if err := scanWallet(rows, &w); err != nil {
			rows.Close()
			return domain.Transfer{}, false, err
		}
		if w.UserID == userID {
			sender = w
			haveSender = true
		}
		if w.ID == receiverWalletID {
			receiver = w
			haveReceiver = true
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return domain.Transfer{}, false, err
	}
	if !haveSender || !haveReceiver {
		return domain.Transfer{}, false, domain.ErrNotFound
	}

	// STEP 2: apply the money rules (they live in the domain layer)
	if err := domain.CheckTransfer(sender, receiver, amount, currency); err != nil {
		return domain.Transfer{}, false, err
	}

	// STEP 3: the two ledger entries must balance (-X and +X = 0)
	entries := []domain.LedgerEntry{
		{WalletID: sender.ID, AmountMinor: -amount.Minor(), Currency: sender.Currency},
		{WalletID: receiver.ID, AmountMinor: amount.Minor(), Currency: sender.Currency},
	}
	if err := domain.ValidateBalanced(entries); err != nil {
		return domain.Transfer{}, false, err
	}

	// STEP 4: insert the transfer
	t := domain.Transfer{
		Reference:        newReference(),
		SenderWalletID:   sender.ID,
		ReceiverWalletID: receiver.ID,
		AmountMinor:      amount.Minor(),
		Currency:         sender.Currency,
		Status:           domain.TransferCompleted,
		Direction:        domain.DirectionSent,
		SenderUserID:     sender.UserID,
		ReceiverUserID:   receiver.UserID,
	}
	err = tx.QueryRow(ctx,
		`INSERT INTO transfers (reference, sender_wallet_id, receiver_wallet_id, amount_minor, currency, status)
		 VALUES ($1, $2::uuid, $3::uuid, $4, $5, $6)
		 RETURNING id::text, created_at`,
		t.Reference, t.SenderWalletID, t.ReceiverWalletID, t.AmountMinor, t.Currency, t.Status,
	).Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return domain.Transfer{}, false, err
	}

	// STEP 5: the ledger transaction, linked to the transfer
	var ledgerTxID string
	err = tx.QueryRow(ctx,
		`INSERT INTO ledger_transactions (transfer_id, type) VALUES ($1::uuid, 'TRANSFER') RETURNING id::text`,
		t.ID,
	).Scan(&ledgerTxID)
	if err != nil {
		return domain.Transfer{}, false, err
	}

	// STEP 6: write each entry and change each balance
	// (the wallets table also has a CHECK that refuses a negative user balance: a second safety net)
	for _, e := range entries {
		if _, err := tx.Exec(ctx,
			`INSERT INTO ledger_entries (ledger_transaction_id, wallet_id, amount_minor, currency)
			 VALUES ($1::uuid, $2::uuid, $3, $4)`,
			ledgerTxID, e.WalletID, e.AmountMinor, e.Currency); err != nil {
			return domain.Transfer{}, false, err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE wallets SET balance_minor = balance_minor + $2 WHERE id = $1::uuid`,
			e.WalletID, e.AmountMinor); err != nil {
			return domain.Transfer{}, false, err
		}
	}

	// STEP 7: audit event (traceable by reference and request ID)
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_events (actor_user_id, action, reference, outcome, request_id)
		 VALUES ($1::uuid, 'TRANSFER_CREATE', $2, 'SUCCESS', $3)`,
		userID, t.Reference, requestID); err != nil {
		return domain.Transfer{}, false, err
	}

	// STEP 8: save the answer in the idempotency record (same transaction)
	saved, err := json.Marshal(storedTransfer{
		ID: t.ID, Reference: t.Reference, SenderWalletID: t.SenderWalletID,
		ReceiverWalletID: t.ReceiverWalletID, AmountMinor: t.AmountMinor,
		Currency: t.Currency, Status: t.Status, CreatedAt: t.CreatedAt.UTC(),
	})
	if err != nil {
		return domain.Transfer{}, false, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE idempotency_records
		 SET response_status = 201, response_body = $2::jsonb
		 WHERE id = $1::uuid`,
		recordID, string(saved)); err != nil {
		return domain.Transfer{}, false, err
	}

	// STEP 9: save everything for real
	if err := tx.Commit(ctx); err != nil {
		return domain.Transfer{}, false, err
	}
	return t, false, nil
}

// RecordFailure writes a rejected attempt to the audit table.
// It is separate from the transfer transaction (which was cancelled).
// No balance or ledger row is touched.
func (r *TransferRepo) RecordFailure(ctx context.Context, userID, code, requestID string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO audit_events (actor_user_id, action, reference, outcome, request_id)
		 VALUES ($1::uuid, 'TRANSFER_CREATE', NULL, $2, $3)`,
		userID, "FAILED:"+code, requestID)
	return err
}

// GetByID returns one transfer plus the owners of both wallets.
// The service decides who may see it.
func (r *TransferRepo) GetByID(ctx context.Context, id string) (domain.Transfer, error) {
	var t domain.Transfer
	err := r.pool.QueryRow(ctx,
		`SELECT t.id::text, t.reference, t.sender_wallet_id::text, t.receiver_wallet_id::text,
		        t.amount_minor, t.currency, t.status, t.created_at,
		        COALESCE(sw.user_id::text, ''), COALESCE(rw.user_id::text, '')
		 FROM transfers t
		 JOIN wallets sw ON sw.id = t.sender_wallet_id
		 JOIN wallets rw ON rw.id = t.receiver_wallet_id
		 WHERE t.id = $1::uuid`, id,
	).Scan(&t.ID, &t.Reference, &t.SenderWalletID, &t.ReceiverWalletID,
		&t.AmountMinor, &t.Currency, &t.Status, &t.CreatedAt,
		&t.SenderUserID, &t.ReceiverUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Transfer{}, domain.ErrNotFound
	}
	return t, err
}

// ListForUser returns transfers the user SENT or RECEIVED, newest first.
// (Unchanged from Day 3.)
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
