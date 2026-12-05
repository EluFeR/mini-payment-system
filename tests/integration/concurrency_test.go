package integration

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/EluFeR/mini-payment-system/internal/app/transfer"
	"github.com/EluFeR/mini-payment-system/internal/domain"
	"github.com/EluFeR/mini-payment-system/internal/repository/postgres"
	"github.com/EluFeR/mini-payment-system/tests/testutil"
)

func newTransferService(pool *pgxpool.Pool) *transfer.Service {
	return transfer.NewService(postgres.NewTransferRepo(pool))
}

func uniqueKey(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func errorCode(err error) string {
	var de *domain.Error
	if errors.As(err, &de) {
		return de.Code
	}
	return "UNEXPECTED: " + err.Error()
}

// 50 requests at the same moment, each sending 10.00 ETB from a wallet that holds only 100.00 ETB.
// EXACTLY 10 may succeed. The wallet must end at exactly 0, never below.
func TestConcurrentTransfersCannotOverspend(t *testing.T) {
	pool := testutil.Pool(t)
	svc := newTransferService(pool)

	sender := testutil.NewFundedUser(t, pool, 10000) // 100.00 ETB
	receiver := testutil.NewFundedUser(t, pool, 0)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	const attempts = 50
	const each = 1000 // 10.00 ETB

	var succeeded, insufficient, other int64
	var wg sync.WaitGroup
	start := make(chan struct{}) // everyone waits here, then all go at once
	runID := uniqueKey("conc")

	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, _, err := svc.Create(ctx, sender.UserID, receiver.WalletID, each, "ETB",
				fmt.Sprintf("%s-%d", runID, i), "concurrency-test")
			switch {
			case err == nil:
				atomic.AddInt64(&succeeded, 1)
			case err == domain.ErrInsufficientFunds:
				atomic.AddInt64(&insufficient, 1)
			default:
				atomic.AddInt64(&other, 1)
				t.Errorf("unexpected error: %s", errorCode(err))
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if succeeded != 10 {
		t.Errorf("expected exactly 10 successes, got %d", succeeded)
	}
	if insufficient != 40 {
		t.Errorf("expected exactly 40 INSUFFICIENT_FUNDS, got %d", insufficient)
	}
	if other != 0 {
		t.Errorf("unexpected errors: %d", other)
	}

	if b := testutil.Balance(t, pool, sender.WalletID); b != 0 {
		t.Errorf("sender balance must be exactly 0, got %d", b)
	}
	if b := testutil.Balance(t, pool, receiver.WalletID); b != 10000 {
		t.Errorf("receiver balance must be 10000, got %d", b)
	}
	if n := testutil.CountTransfersFrom(t, pool, sender.WalletID); n != 10 {
		t.Errorf("expected 10 transfer rows, got %d", n)
	}
	if s := testutil.LedgerSum(t, pool, sender.WalletID); s != 0 {
		t.Errorf("sender ledger total should be 0, got %d", s)
	}
	if s := testutil.LedgerSum(t, pool, receiver.WalletID); s != 10000 {
		t.Errorf("receiver ledger total should be 10000, got %d", s)
	}
	if n := testutil.ReconcileMismatches(t, pool); n != 0 {
		t.Errorf("reconciliation found %d mismatching wallets", n)
	}
}

// A sends to B and B sends to A at the same time, many times.
// Locking wallets in the same order must prevent a deadlock (the context would time out).
func TestOppositeTransfersDoNotDeadlock(t *testing.T) {
	pool := testutil.Pool(t)
	svc := newTransferService(pool)

	a := testutil.NewFundedUser(t, pool, 100000)
	b := testutil.NewFundedUser(t, pool, 100000)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const each = 20
	var wg sync.WaitGroup
	start := make(chan struct{})
	runID := uniqueKey("opp")

	for i := 0; i < each; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			<-start
			if _, _, err := svc.Create(ctx, a.UserID, b.WalletID, 100, "ETB", fmt.Sprintf("%s-a-%d", runID, i), "opp-test"); err != nil {
				t.Errorf("A to B failed: %s", errorCode(err))
			}
		}(i)
		go func(i int) {
			defer wg.Done()
			<-start
			if _, _, err := svc.Create(ctx, b.UserID, a.WalletID, 100, "ETB", fmt.Sprintf("%s-b-%d", runID, i), "opp-test"); err != nil {
				t.Errorf("B to A failed: %s", errorCode(err))
			}
		}(i)
	}
	close(start)
	wg.Wait()

	// 20 x 100 each way cancels out, and no money appeared or vanished
	if x := testutil.Balance(t, pool, a.WalletID); x != 100000 {
		t.Errorf("A should be back at 100000, got %d", x)
	}
	if x := testutil.Balance(t, pool, b.WalletID); x != 100000 {
		t.Errorf("B should be back at 100000, got %d", x)
	}
	if n := testutil.ReconcileMismatches(t, pool); n != 0 {
		t.Errorf("reconciliation found %d mismatching wallets", n)
	}
}
