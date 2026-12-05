package integration

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/EluFeR/mini-payment-system/internal/domain"
	"github.com/EluFeR/mini-payment-system/tests/testutil"
)

func TestRetryWithSameKeyDoesNotTransferTwice(t *testing.T) {
	pool := testutil.Pool(t)
	svc := newTransferService(pool)
	ctx := context.Background()

	a := testutil.NewFundedUser(t, pool, 10000)
	b := testutil.NewFundedUser(t, pool, 0)
	key := uniqueKey("retry")

	first, replayed, err := svc.Create(ctx, a.UserID, b.WalletID, 500, "ETB", key, "idem-1")
	if err != nil || replayed {
		t.Fatalf("first call: replayed=%v err=%v", replayed, err)
	}

	second, replayed, err := svc.Create(ctx, a.UserID, b.WalletID, 500, "ETB", key, "idem-2")
	if err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if !replayed {
		t.Error("the retry must be marked as a replay")
	}
	if second.ID != first.ID || second.Reference != first.Reference {
		t.Errorf("the retry must return the ORIGINAL transfer: %s vs %s", second.ID, first.ID)
	}

	if x := testutil.Balance(t, pool, a.WalletID); x != 9500 {
		t.Errorf("sender should have 9500 (moved once), got %d", x)
	}
	if x := testutil.Balance(t, pool, b.WalletID); x != 500 {
		t.Errorf("receiver should have 500, got %d", x)
	}
	if n := testutil.CountTransfersFrom(t, pool, a.WalletID); n != 1 {
		t.Errorf("expected 1 transfer row, got %d", n)
	}
}

func TestSameKeyDifferentRequestIsConflict(t *testing.T) {
	pool := testutil.Pool(t)
	svc := newTransferService(pool)
	ctx := context.Background()

	a := testutil.NewFundedUser(t, pool, 10000)
	b := testutil.NewFundedUser(t, pool, 0)
	key := uniqueKey("conflict")

	if _, _, err := svc.Create(ctx, a.UserID, b.WalletID, 500, "ETB", key, "c-1"); err != nil {
		t.Fatal(err)
	}
	_, _, err := svc.Create(ctx, a.UserID, b.WalletID, 600, "ETB", key, "c-2") // different amount
	if err != domain.ErrIdempotencyConflict {
		t.Errorf("expected IDEMPOTENCY_CONFLICT, got %v", err)
	}

	if x := testutil.Balance(t, pool, a.WalletID); x != 9500 {
		t.Errorf("only the first transfer may have happened, balance %d", x)
	}
}

func TestMissingKeyIsRejected(t *testing.T) {
	pool := testutil.Pool(t)
	svc := newTransferService(pool)

	a := testutil.NewFundedUser(t, pool, 1000)
	b := testutil.NewFundedUser(t, pool, 0)

	_, _, err := svc.Create(context.Background(), a.UserID, b.WalletID, 100, "ETB", "", "m-1")
	if err != domain.ErrIdempotencyKeyNeeded {
		t.Errorf("expected IDEMPOTENCY_KEY_REQUIRED, got %v", err)
	}
}

// The key is unique PER USER: two different users may use the same key text.
func TestSameKeyFromTwoUsersIsAllowed(t *testing.T) {
	pool := testutil.Pool(t)
	svc := newTransferService(pool)
	ctx := context.Background()

	a := testutil.NewFundedUser(t, pool, 1000)
	b := testutil.NewFundedUser(t, pool, 1000)
	key := uniqueKey("shared")

	if _, _, err := svc.Create(ctx, a.UserID, b.WalletID, 100, "ETB", key, "u-1"); err != nil {
		t.Fatalf("user A: %v", err)
	}
	if _, replayed, err := svc.Create(ctx, b.UserID, a.WalletID, 100, "ETB", key, "u-2"); err != nil || replayed {
		t.Errorf("user B must be treated as a NEW request: replayed=%v err=%v", replayed, err)
	}
}

// 20 identical requests at the same moment: exactly ONE transfer, the other 19 get the saved answer.
func TestParallelRetriesCreateOneTransfer(t *testing.T) {
	pool := testutil.Pool(t)
	svc := newTransferService(pool)

	a := testutil.NewFundedUser(t, pool, 10000)
	b := testutil.NewFundedUser(t, pool, 0)
	key := uniqueKey("parallel")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const n = 20
	ids := make([]string, n)
	replays := make([]bool, n)
	errs := make([]error, n)

	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			tr, replayed, err := svc.Create(ctx, a.UserID, b.WalletID, 700, "ETB", key, "parallel-test")
			ids[i], replays[i], errs[i] = tr.ID, replayed, err
		}(i)
	}
	close(start)
	wg.Wait()

	created := 0
	for i := 0; i < n; i++ {
		if errs[i] != nil {
			t.Fatalf("request %d failed: %v", i, errs[i])
		}
		if !replays[i] {
			created++
		}
		if ids[i] != ids[0] {
			t.Errorf("request %d returned a different transfer id", i)
		}
	}
	if created != 1 {
		t.Errorf("exactly 1 request should create the transfer, got %d", created)
	}
	if c := testutil.CountTransfersFrom(t, pool, a.WalletID); c != 1 {
		t.Errorf("expected 1 transfer row, got %d", c)
	}
	if x := testutil.Balance(t, pool, a.WalletID); x != 9300 {
		t.Errorf("money must move once: expected 9300, got %d", x)
	}
}
