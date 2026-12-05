package testutil

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/EluFeR/mini-payment-system/internal/domain"
	"github.com/EluFeR/mini-payment-system/internal/repository/postgres"
)

var counter atomic.Int64

// Pool connects to the real database.
// If REQUIRE_DB=1, a missing database FAILS the test. Otherwise the test is skipped.
func Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	_ = godotenv.Load("../../.env") // tests run inside tests/integration
	required := os.Getenv("REQUIRE_DB") == "1"

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		if required {
			t.Fatal("DATABASE_URL is not set (REQUIRE_DB=1)")
		}
		t.Skip("DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := postgres.NewPool(ctx, url)
	if err != nil {
		if required {
			t.Fatalf("database not reachable: %v", err)
		}
		t.Skipf("database not reachable: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// TestUser is a user and wallet created just for a test.
type TestUser struct {
	UserID   string
	WalletID string
}

// NewFundedUser creates a user with a wallet and gives it test money (through the ledger).
func NewFundedUser(t *testing.T, pool *pgxpool.Pool, fundMinor int64) TestUser {
	t.Helper()
	ctx := context.Background()

	email := fmt.Sprintf("test-%d-%d@example.com", time.Now().UnixNano(), counter.Add(1))
	u, w, err := postgres.NewUserRepo(pool).CreateUserWithWallet(ctx, email, "not-a-real-hash", "ETB")
	if err != nil {
		t.Fatalf("create test user: %v", err)
	}
	if fundMinor > 0 {
		m, err := domain.NewMoney(fundMinor)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := postgres.NewWalletRepo(pool).Fund(ctx, u.ID, m, "test-setup"); err != nil {
			t.Fatalf("fund test user: %v", err)
		}
	}
	return TestUser{UserID: u.ID, WalletID: w.ID}
}

func Balance(t *testing.T, pool *pgxpool.Pool, walletID string) int64 {
	t.Helper()
	var v int64
	err := pool.QueryRow(context.Background(),
		`SELECT balance_minor FROM wallets WHERE id = $1::uuid`, walletID).Scan(&v)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// LedgerSum is the total of all ledger entries of a wallet.
func LedgerSum(t *testing.T, pool *pgxpool.Pool, walletID string) int64 {
	t.Helper()
	var v int64
	err := pool.QueryRow(context.Background(),
		`SELECT COALESCE(SUM(amount_minor), 0)::bigint FROM ledger_entries WHERE wallet_id = $1::uuid`,
		walletID).Scan(&v)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func CountTransfersFrom(t *testing.T, pool *pgxpool.Pool, walletID string) int64 {
	t.Helper()
	var v int64
	err := pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM transfers WHERE sender_wallet_id = $1::uuid`, walletID).Scan(&v)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// ReconcileMismatches counts wallets whose saved balance differs from the ledger. It must be 0.
func ReconcileMismatches(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	var v int64
	err := pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM (
		   SELECT w.id
		   FROM wallets w
		   LEFT JOIN ledger_entries e ON e.wallet_id = w.id
		   GROUP BY w.id, w.balance_minor
		   HAVING w.balance_minor <> COALESCE(SUM(e.amount_minor), 0)
		 ) x`).Scan(&v)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// UnbalancedLedgerTransactions counts ledger transactions whose entries do not add up to 0. It must be 0.
func UnbalancedLedgerTransactions(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	var v int64
	err := pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM (
		   SELECT ledger_transaction_id
		   FROM ledger_entries
		   GROUP BY ledger_transaction_id
		   HAVING SUM(amount_minor) <> 0
		 ) x`).Scan(&v)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
