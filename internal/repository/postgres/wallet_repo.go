package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

type WalletRepo struct {
	pool *pgxpool.Pool
}

func NewWalletRepo(pool *pgxpool.Pool) *WalletRepo {
	return &WalletRepo{pool: pool}
}

// Fixed column list (written by us, never from user input).
const walletColumns = `id::text, COALESCE(user_id::text, ''), wallet_type, currency, status, balance_minor, created_at`

func scanWallet(row pgx.Row, w *domain.Wallet) error {
	return row.Scan(&w.ID, &w.UserID, &w.Type, &w.Currency, &w.Status, &w.BalanceMinor, &w.CreatedAt)
}

func (r *WalletRepo) ListByUser(ctx context.Context, userID string) ([]domain.Wallet, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+walletColumns+` FROM wallets WHERE user_id = $1::uuid ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	wallets := []domain.Wallet{}
	for rows.Next() {
		var w domain.Wallet
		if err := scanWallet(rows, &w); err != nil {
			return nil, err
		}
		wallets = append(wallets, w)
	}
	return wallets, rows.Err()
}

func (r *WalletRepo) GetByID(ctx context.Context, id string) (domain.Wallet, error) {
	var w domain.Wallet
	err := scanWallet(r.pool.QueryRow(ctx,
		`SELECT `+walletColumns+` FROM wallets WHERE id = $1::uuid`, id), &w)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Wallet{}, domain.ErrNotFound
	}
	return w, err
}

// Fund gives test money to the user's wallet. The money comes from the SYSTEM wallet.
// Everything happens in ONE database transaction:
//  1. lock both wallets
//  2. create a ledger transaction (type FUNDING)
//  3. write the two ledger entries (system -X, user +X)
//  4. update both balances
//  5. write an audit event
//
// If anything fails, nothing is saved.
func (r *WalletRepo) Fund(ctx context.Context, userID string, amount domain.Money, requestID string) (domain.Wallet, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Wallet{}, err
	}
	defer tx.Rollback(ctx)

	// Lock both wallets. "ORDER BY id" means we always lock in the same order,
	// which avoids deadlocks (two requests waiting for each other forever).
	rows, err := tx.Query(ctx,
		`SELECT `+walletColumns+` FROM wallets
		 WHERE user_id = $1::uuid OR id = $2::uuid
		 ORDER BY id
		 FOR UPDATE`,
		userID, domain.SystemWalletID)
	if err != nil {
		return domain.Wallet{}, err
	}

	var userWallet, systemWallet *domain.Wallet
	for rows.Next() {
		var w domain.Wallet
		if err := scanWallet(rows, &w); err != nil {
			rows.Close()
			return domain.Wallet{}, err
		}
		if w.IsSystem() {
			systemWallet = &w
		} else {
			userWallet = &w
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return domain.Wallet{}, err
	}

	if userWallet == nil || systemWallet == nil {
		return domain.Wallet{}, domain.ErrNotFound
	}
	if !userWallet.IsActive() {
		return domain.Wallet{}, domain.ErrWalletBlocked
	}
	if userWallet.Currency != systemWallet.Currency {
		return domain.Wallet{}, domain.ErrCurrencyMismatch
	}

	entries := []domain.LedgerEntry{
		{WalletID: systemWallet.ID, AmountMinor: -amount.Minor(), Currency: userWallet.Currency},
		{WalletID: userWallet.ID, AmountMinor: amount.Minor(), Currency: userWallet.Currency},
	}
	if err := domain.ValidateBalanced(entries); err != nil {
		return domain.Wallet{}, err
	}

	var ledgerTxID string
	err = tx.QueryRow(ctx,
		`INSERT INTO ledger_transactions (type) VALUES ('FUNDING') RETURNING id::text`,
	).Scan(&ledgerTxID)
	if err != nil {
		return domain.Wallet{}, err
	}

	for _, e := range entries {
		if _, err := tx.Exec(ctx,
			`INSERT INTO ledger_entries (ledger_transaction_id, wallet_id, amount_minor, currency)
			 VALUES ($1::uuid, $2::uuid, $3, $4)`,
			ledgerTxID, e.WalletID, e.AmountMinor, e.Currency); err != nil {
			return domain.Wallet{}, err
		}

		var newBalance int64
		if err := tx.QueryRow(ctx,
			`UPDATE wallets SET balance_minor = balance_minor + $2
			 WHERE id = $1::uuid RETURNING balance_minor`,
			e.WalletID, e.AmountMinor).Scan(&newBalance); err != nil {
			return domain.Wallet{}, err
		}
		if e.WalletID == userWallet.ID {
			userWallet.BalanceMinor = newBalance
		}
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_events (actor_user_id, action, reference, outcome, request_id)
		 VALUES ($1::uuid, 'WALLET_FUNDING', $2, 'SUCCESS', $3)`,
		userID, ledgerTxID, requestID); err != nil {
		return domain.Wallet{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Wallet{}, err
	}
	return *userWallet, nil
}
