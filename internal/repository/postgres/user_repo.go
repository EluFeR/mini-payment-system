package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

// CreateUserWithWallet creates the user AND the default wallet in ONE transaction.
// If the wallet fails, the user is cancelled too. Never one without the other.
func (r *UserRepo) CreateUserWithWallet(ctx context.Context, email, passwordHash, currency string) (domain.User, domain.Wallet, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.User{}, domain.Wallet{}, err
	}  
	defer tx.Rollback(ctx) // does nothing if we already committed

	var u domain.User                                 
	err = tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash)
		 VALUES ($1, $2)
		 RETURNING id::text, email, status, created_at`,
		email, passwordHash,
	).Scan(&u.ID, &u.Email, &u.Status, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		// 23505 = "unique violation": this email already exists
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, domain.Wallet{}, domain.ErrEmailAlreadyUsed
		}
		return domain.User{}, domain.Wallet{}, err
	}

	var w domain.Wallet
	err = tx.QueryRow(ctx,
		`INSERT INTO wallets (user_id, wallet_type, currency)
		 VALUES ($1::uuid, 'USER', $2)
		 RETURNING id::text, COALESCE(user_id::text, ''), wallet_type,
		           currency, status, balance_minor, created_at`,
		u.ID, currency,
	).Scan(&w.ID, &w.UserID, &w.Type, &w.Currency, &w.Status, &w.BalanceMinor, &w.CreatedAt)
	if err != nil {
		return domain.User{}, domain.Wallet{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.User{}, domain.Wallet{}, err
	}
	u.PasswordHash = "" // never send this around
	return u, w, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx,
		`SELECT id::text, email, password_hash, status, created_at
		 FROM users WHERE email = $1`, email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Status, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx,
		`SELECT id::text, email, status, created_at
		 FROM users WHERE id = $1::uuid`, id,
	).Scan(&u.ID, &u.Email, &u.Status, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}