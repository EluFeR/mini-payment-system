package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/EluFeR/mini-payment-system/internal/bootstrap"
	"github.com/EluFeR/mini-payment-system/internal/config"
	"github.com/EluFeR/mini-payment-system/tests/testutil"
)

const (
	testPassword   = "StrongPass123"
	systemWalletID = "00000000-0000-0000-0000-000000000001"
)

var emailCounter atomic.Int64

// ---------- Helpers: a tiny HTTP client for the tests ----------

func testConfig(env string) config.Config {
	return config.Config{
		Env:                    env,
		Port:                   "0",
		JWTSecret:              "integration-test-secret-123456",
		JWTExpiry:              15 * time.Minute,
		DefaultCurrency:        "ETB",
		RateLimitPerMinute:     1_000_000,
		AuthRateLimitPerMinute: 1_000_000,
	}
}

type api struct {
	t    *testing.T
	base string
	pool *pgxpool.Pool
}

// startAPI starts the REAL application on a temporary local web server.
func startAPI(t *testing.T, cfg config.Config) *api {
	t.Helper()
	pool := testutil.Pool(t)
	srv := httptest.NewServer(bootstrap.NewHandler(pool, cfg))
	t.Cleanup(srv.Close)
	return &api{t: t, base: srv.URL, pool: pool}
}

type reply struct {
	Status int
	Header http.Header
	Body   map[string]any
}

func (r reply) code() string {
	e, _ := r.Body["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}
func (r reply) str(key string) string { s, _ := r.Body[key].(string); return s }
func (r reply) num(key string) int64  { f, _ := r.Body[key].(float64); return int64(f) }
func (r reply) nested(key string) map[string]any {
	m, _ := r.Body[key].(map[string]any)
	return m
}

func (a *api) call(method, path, token string, headers map[string]string, body any) reply {
	a.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			a.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, a.base+path, reader)
	if err != nil {
		a.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer res.Body.Close()

	raw, _ := io.ReadAll(res.Body)
	out := reply{Status: res.StatusCode, Header: res.Header}
	_ = json.Unmarshal(raw, &out.Body)
	return out
}

// expect checks the HTTP status and the error code ("" means: no error expected).
func (a *api) expect(r reply, status int, code string) {
	a.t.Helper()
	if r.Status != status || r.code() != code {
		a.t.Fatalf("expected %d %q, got %d %q (body: %v)", status, code, r.Status, r.code(), r.Body)
	}
}

type apiUser struct {
	Email, Token, UserID, WalletID string
}

// newUser registers AND logs in a brand-new user, through the real API.
func (a *api) newUser() apiUser {
	a.t.Helper()
	email := fmt.Sprintf("api-%d-%d@example.com", time.Now().UnixNano(), emailCounter.Add(1))
	creds := map[string]string{"email": email, "password": testPassword}

	reg := a.call("POST", "/api/v1/auth/register", "", nil, creds)
	a.expect(reg, 201, "")
	login := a.call("POST", "/api/v1/auth/login", "", nil, creds)
	a.expect(login, 200, "")

	return apiUser{
		Email:    email,
		Token:    login.str("access_token"),
		UserID:   fmt.Sprint(reg.nested("user")["id"]),
		WalletID: fmt.Sprint(reg.nested("wallet")["id"]),
	}
}

func (a *api) fund(u apiUser, amount int64) {
	a.t.Helper()
	a.expect(a.call("POST", "/api/v1/dev/fund", u.Token, nil, map[string]any{"amount_minor": amount}), 200, "")
}

func (a *api) balance(u apiUser) int64 {
	a.t.Helper()
	r := a.call("GET", "/api/v1/wallets/"+u.WalletID+"/balance", u.Token, nil, nil)
	a.expect(r, 200, "")
	return r.num("balance_minor")
}

func (a *api) send(from apiUser, toWallet string, amount int64, key string) reply {
	a.t.Helper()
	headers := map[string]string{}
	if key != "" {
		headers["Idempotency-Key"] = key
	}
	return a.call("POST", "/api/v1/transfers", from.Token, headers, map[string]any{
		"receiver_wallet_id": toWallet, "amount_minor": amount, "currency": "ETB",
	})
}

func (a *api) setWalletStatus(walletID, status string) {
	a.t.Helper()
	_, err := a.pool.Exec(context.Background(),
		`UPDATE wallets SET status = $2 WHERE id = $1::uuid`, walletID, status)
	if err != nil {
		a.t.Fatal(err)
	}
}

// ---------- Tests ----------

func TestAPIHealth(t *testing.T) {
	a := startAPI(t, testConfig("development"))

	r := a.call("GET", "/healthz", "", nil, nil)
	if r.Status != 200 || r.str("status") != "ok" {
		t.Errorf("healthz: %d %v", r.Status, r.Body)
	}
	r = a.call("GET", "/readyz", "", nil, nil)
	if r.Status != 200 || r.str("status") != "ready" {
		t.Errorf("readyz: %d %v", r.Status, r.Body)
	}
}

func TestAPIRegisterAndLogin(t *testing.T) {
	a := startAPI(t, testConfig("development"))

	abel := a.newUser()
	sara := a.newUser()
	if abel.WalletID == sara.WalletID || abel.UserID == sara.UserID {
		t.Fatal("two users must get separate wallets")
	}

	// Duplicate email
	dup := a.call("POST", "/api/v1/auth/register", "", nil,
		map[string]string{"email": abel.Email, "password": testPassword})
	a.expect(dup, 409, "EMAIL_ALREADY_USED")

	// Bad input
	a.expect(a.call("POST", "/api/v1/auth/register", "", nil,
		map[string]string{"email": "not-an-email", "password": testPassword}), 400, "VALIDATION_ERROR")
	a.expect(a.call("POST", "/api/v1/auth/register", "", nil,
		map[string]string{"email": "x@example.com", "password": "123"}), 400, "VALIDATION_ERROR")

	// Wrong password and unknown email give the SAME answer
	a.expect(a.call("POST", "/api/v1/auth/login", "", nil,
		map[string]string{"email": abel.Email, "password": "WrongPass999"}), 401, "INVALID_CREDENTIALS")
	a.expect(a.call("POST", "/api/v1/auth/login", "", nil,
		map[string]string{"email": "nobody@example.com", "password": testPassword}), 401, "INVALID_CREDENTIALS")

	// Login answer shape
	login := a.call("POST", "/api/v1/auth/login", "", nil,
		map[string]string{"email": abel.Email, "password": testPassword})
	if login.str("token_type") != "Bearer" || login.num("expires_in") != 900 {
		t.Errorf("unexpected login answer: %v", login.Body)
	}

	// /me
	me := a.call("GET", "/api/v1/me", abel.Token, nil, nil)
	a.expect(me, 200, "")
	if me.str("email") != abel.Email {
		t.Errorf("me returned %q, want %q", me.str("email"), abel.Email)
	}
	if _, leaked := me.Body["password_hash"]; leaked {
		t.Error("password_hash must never be returned")
	}
	a.expect(a.call("GET", "/api/v1/me", "", nil, nil), 401, "UNAUTHORIZED")
	a.expect(a.call("GET", "/api/v1/me", "garbage-token", nil, nil), 401, "UNAUTHORIZED")
}

func TestAPITransferHappyPath(t *testing.T) {
	a := startAPI(t, testConfig("development"))
	abel, sara, carol := a.newUser(), a.newUser(), a.newUser()
	a.fund(abel, 100000)

	r := a.send(abel, sara.WalletID, 25000, uniqueKey("happy"))
	a.expect(r, 201, "")
	if r.str("status") != "COMPLETED" || r.str("reference") == "" || r.num("amount_minor") != 25000 {
		t.Fatalf("unexpected transfer: %v", r.Body)
	}
	transferID := r.str("id")

	if b := a.balance(abel); b != 75000 {
		t.Errorf("abel should have 75000, got %d", b)
	}
	if b := a.balance(sara); b != 25000 {
		t.Errorf("sara should have 25000, got %d", b)
	}

	// History: the sender sees SENT, the receiver sees RECEIVED
	for _, c := range []struct {
		who  apiUser
		want string
	}{{abel, "SENT"}, {sara, "RECEIVED"}} {
		h := a.call("GET", "/api/v1/transfers", c.who.Token, nil, nil)
		a.expect(h, 200, "")
		items, _ := h.Body["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("%s: expected 1 item, got %d", c.want, len(items))
		}
		first := items[0].(map[string]any)
		if first["direction"] != c.want || first["reference"] != r.str("reference") {
			t.Errorf("%s: unexpected item %v", c.want, first)
		}
	}

	// Only the two people involved may read the transfer
	a.expect(a.call("GET", "/api/v1/transfers/"+transferID, abel.Token, nil, nil), 200, "")
	a.expect(a.call("GET", "/api/v1/transfers/"+transferID, sara.Token, nil, nil), 200, "")
	a.expect(a.call("GET", "/api/v1/transfers/"+transferID, carol.Token, nil, nil), 403, "FORBIDDEN")
	a.expect(a.call("GET", "/api/v1/transfers/11111111-1111-1111-1111-111111111111", abel.Token, nil, nil), 404, "NOT_FOUND")
	a.expect(a.call("GET", "/api/v1/transfers/abc", abel.Token, nil, nil), 400, "VALIDATION_ERROR")
	a.expect(a.call("GET", "/api/v1/transfers/"+transferID, "", nil, nil), 401, "UNAUTHORIZED")

	// The ledger has two balanced entries for this transfer
	var entries, total int64
	err := a.pool.QueryRow(context.Background(),
		`SELECT COUNT(*), COALESCE(SUM(e.amount_minor), 0)::bigint
		 FROM ledger_entries e
		 JOIN ledger_transactions lt ON lt.id = e.ledger_transaction_id
		 WHERE lt.transfer_id = $1::uuid`, transferID).Scan(&entries, &total)
	if err != nil {
		t.Fatal(err)
	}
	if entries != 2 || total != 0 {
		t.Errorf("expected 2 entries adding to 0, got %d entries and total %d", entries, total)
	}
}

func TestAPITransferFailures(t *testing.T) {
	a := startAPI(t, testConfig("development"))
	abel, sara := a.newUser(), a.newUser()
	a.fund(abel, 10000)

	a.expect(a.send(abel, sara.WalletID, 999999, uniqueKey("f")), 422, "INSUFFICIENT_FUNDS")
	a.expect(a.send(abel, sara.WalletID, 0, uniqueKey("f")), 400, "INVALID_AMOUNT")
	a.expect(a.send(abel, sara.WalletID, -100, uniqueKey("f")), 400, "INVALID_AMOUNT")
	a.expect(a.send(abel, abel.WalletID, 100, uniqueKey("f")), 422, "SELF_TRANSFER_NOT_ALLOWED")
	a.expect(a.send(abel, systemWalletID, 100, uniqueKey("f")), 404, "NOT_FOUND")
	a.expect(a.send(abel, "11111111-1111-1111-1111-111111111111", 100, uniqueKey("f")), 404, "NOT_FOUND")
	a.expect(a.send(abel, "abc", 100, uniqueKey("f")), 400, "VALIDATION_ERROR")
	a.expect(a.send(abel, sara.WalletID, 100, ""), 400, "IDEMPOTENCY_KEY_REQUIRED")

	// Wrong currency
	usd := a.call("POST", "/api/v1/transfers", abel.Token,
		map[string]string{"Idempotency-Key": uniqueKey("f")},
		map[string]any{"receiver_wallet_id": sara.WalletID, "amount_minor": 100, "currency": "USD"})
	a.expect(usd, 422, "CURRENCY_MISMATCH")

	// No token
	a.expect(a.call("POST", "/api/v1/transfers", "", nil, map[string]any{}), 401, "UNAUTHORIZED")

	// Blocked sender, then blocked receiver
	a.setWalletStatus(abel.WalletID, "BLOCKED")
	a.expect(a.send(abel, sara.WalletID, 100, uniqueKey("f")), 422, "WALLET_BLOCKED")
	a.setWalletStatus(abel.WalletID, "ACTIVE")
	a.setWalletStatus(sara.WalletID, "BLOCKED")
	a.expect(a.send(abel, sara.WalletID, 100, uniqueKey("f")), 422, "WALLET_BLOCKED")
	a.setWalletStatus(sara.WalletID, "ACTIVE")

	// Not one of those failures moved money
	if b := a.balance(abel); b != 10000 {
		t.Errorf("abel must still have 10000, got %d", b)
	}
	if b := a.balance(sara); b != 0 {
		t.Errorf("sara must still have 0, got %d", b)
	}

	// The exact whole balance is allowed, one santim more is not
	a.expect(a.send(abel, sara.WalletID, 10000, uniqueKey("f")), 201, "")
	a.expect(a.send(abel, sara.WalletID, 1, uniqueKey("f")), 422, "INSUFFICIENT_FUNDS")
	if b := a.balance(abel); b != 0 {
		t.Errorf("abel should be exactly 0, got %d", b)
	}
}

func TestAPIIdempotency(t *testing.T) {
	a := startAPI(t, testConfig("development"))
	abel, sara := a.newUser(), a.newUser()
	a.fund(abel, 10000)
	a.fund(sara, 1000)
	key := uniqueKey("api-idem")

	first := a.send(abel, sara.WalletID, 500, key)
	a.expect(first, 201, "")
	if first.Header.Get("Idempotent-Replayed") != "" {
		t.Error("the first answer must not be marked as a replay")
	}

	retry := a.send(abel, sara.WalletID, 500, key)
	a.expect(retry, 201, "")
	if retry.str("id") != first.str("id") || retry.str("reference") != first.str("reference") {
		t.Errorf("a retry must return the ORIGINAL transfer: %v vs %v", retry.Body, first.Body)
	}
	if retry.Header.Get("Idempotent-Replayed") != "true" {
		t.Error("a retry must have the header Idempotent-Replayed: true")
	}

	if b := a.balance(abel); b != 9500 {
		t.Errorf("money must move once: abel should have 9500, got %d", b)
	}

	// Same key, different request
	a.expect(a.send(abel, sara.WalletID, 600, key), 409, "IDEMPOTENCY_CONFLICT")
	if b := a.balance(abel); b != 9500 {
		t.Errorf("a conflict must not move money, abel has %d", b)
	}

	// Keys belong to one user: Sara may use the same key text
	a.expect(a.send(sara, abel.WalletID, 100, key), 201, "")
}

func TestAPIAuthorization(t *testing.T) {
	a := startAPI(t, testConfig("development"))
	abel, sara := a.newUser(), a.newUser()

	// Own wallet works
	a.expect(a.call("GET", "/api/v1/wallets/"+abel.WalletID+"/balance", abel.Token, nil, nil), 200, "")
	// Somebody else's wallet, and the bank wallet, are forbidden
	a.expect(a.call("GET", "/api/v1/wallets/"+sara.WalletID+"/balance", abel.Token, nil, nil), 403, "FORBIDDEN")
	a.expect(a.call("GET", "/api/v1/wallets/"+systemWalletID+"/balance", abel.Token, nil, nil), 403, "FORBIDDEN")
	a.expect(a.call("GET", "/api/v1/wallets/11111111-1111-1111-1111-111111111111/balance", abel.Token, nil, nil), 404, "NOT_FOUND")
	a.expect(a.call("GET", "/api/v1/wallets/abc/balance", abel.Token, nil, nil), 400, "VALIDATION_ERROR")
	a.expect(a.call("GET", "/api/v1/wallets/"+abel.WalletID+"/balance", "", nil, nil), 401, "UNAUTHORIZED")

	// The wallet list only holds my own wallet
	list := a.call("GET", "/api/v1/wallets", abel.Token, nil, nil)
	a.expect(list, 200, "")
	wallets, _ := list.Body["wallets"].([]any)
	if len(wallets) != 1 || wallets[0].(map[string]any)["id"] != abel.WalletID {
		t.Errorf("wallet list must hold only my wallet, got %v", list.Body)
	}
}

func TestAPIPaginationNewestFirstNoGapsNoRepeats(t *testing.T) {
	a := startAPI(t, testConfig("development"))
	abel, sara := a.newUser(), a.newUser()
	a.fund(abel, 100000)

	var want []string // newest first
	for i := 0; i < 5; i++ {
		r := a.send(abel, sara.WalletID, 100, uniqueKey("page"))
		a.expect(r, 201, "")
		want = append([]string{r.str("reference")}, want...)
	}

	var got []string
	cursor := ""
	for page := 0; page < 10; page++ {
		path := "/api/v1/transfers?limit=2"
		if cursor != "" {
			path += "&cursor=" + url.QueryEscape(cursor)
		}
		r := a.call("GET", path, abel.Token, nil, nil)
		a.expect(r, 200, "")
		items, _ := r.Body["items"].([]any)
		if len(items) > 2 {
			t.Fatalf("a page must have at most 2 items, got %d", len(items))
		}
		for _, it := range items {
			got = append(got, it.(map[string]any)["reference"].(string))
		}
		next, _ := r.Body["next_cursor"].(string)
		if next == "" {
			break
		}
		cursor = next
	}

	if len(got) != len(want) {
		t.Fatalf("expected %d transfers over all pages, got %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("position %d: want %s, got %s (order must be newest first, no repeats)", i, want[i], got[i])
		}
	}

	// Bad paging input
	a.expect(a.call("GET", "/api/v1/transfers?limit=0", abel.Token, nil, nil), 400, "VALIDATION_ERROR")
	a.expect(a.call("GET", "/api/v1/transfers?limit=500", abel.Token, nil, nil), 400, "VALIDATION_ERROR")
	a.expect(a.call("GET", "/api/v1/transfers?cursor=garbage", abel.Token, nil, nil), 400, "VALIDATION_ERROR")
}

func TestAPIDevFundingOnlyInDevelopment(t *testing.T) {
	// In "production" the funding route must not exist at all
	prod := startAPI(t, testConfig("production"))
	u := prod.newUser()
	r := prod.call("POST", "/api/v1/dev/fund", u.Token, nil, map[string]any{"amount_minor": 100000})
	if r.Status != 404 {
		t.Errorf("funding must not exist outside development, got %d", r.Status)
	}
	if b := prod.balance(u); b != 0 {
		t.Errorf("no money may appear in production, got %d", b)
	}

	// In development it works, but only with good input and a token
	dev := startAPI(t, testConfig("development"))
	d := dev.newUser()
	dev.expect(dev.call("POST", "/api/v1/dev/fund", d.Token, nil, map[string]any{"amount_minor": 0}), 400, "INVALID_AMOUNT")
	dev.expect(dev.call("POST", "/api/v1/dev/fund", d.Token, nil, map[string]any{"amount_minor": -5}), 400, "INVALID_AMOUNT")
	dev.expect(dev.call("POST", "/api/v1/dev/fund", "", nil, map[string]any{"amount_minor": 100}), 401, "UNAUTHORIZED")
	dev.fund(d, 5000)
	if b := dev.balance(d); b != 5000 {
		t.Errorf("expected 5000, got %d", b)
	}
}

func TestAPIRequestIDAndAuditTrail(t *testing.T) {
	a := startAPI(t, testConfig("development"))

	// A request ID sent by the caller is kept, in the header AND in the error body
	r := a.call("GET", "/api/v1/me", "", map[string]string{"X-Request-ID": "trace-me-1"}, nil)
	if r.Header.Get("X-Request-ID") != "trace-me-1" {
		t.Errorf("header should keep the caller's request ID, got %q", r.Header.Get("X-Request-ID"))
	}
	if r.nested("error")["request_id"] != "trace-me-1" {
		t.Errorf("error body should hold the request ID, got %v", r.Body)
	}

	// Without one, the server makes one
	r = a.call("GET", "/healthz", "", nil, nil)
	if r.Header.Get("X-Request-ID") == "" {
		t.Error("the server must create a request ID")
	}

	// An unsafe request ID is replaced
	r = a.call("GET", "/healthz", "", map[string]string{"X-Request-ID": "bad id with spaces"}, nil)
	if r.Header.Get("X-Request-ID") == "bad id with spaces" {
		t.Error("an unsafe request ID must be replaced")
	}

	// A transfer can be traced from its request ID to the audit table
	abel, sara := a.newUser(), a.newUser()
	a.fund(abel, 1000)
	id := fmt.Sprintf("audit-%d", time.Now().UnixNano())
	a.expect(a.call("POST", "/api/v1/transfers", abel.Token,
		map[string]string{"Idempotency-Key": uniqueKey("audit"), "X-Request-ID": id},
		map[string]any{"receiver_wallet_id": sara.WalletID, "amount_minor": 100, "currency": "ETB"}), 201, "")

	var n int64
	err := a.pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM audit_events WHERE request_id = $1 AND outcome = 'SUCCESS' AND reference LIKE 'TRF-%'`,
		id).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("expected 1 audit event for request ID %s, got %d", id, n)
	}
}

func TestAPIRateLimit(t *testing.T) {
	cfg := testConfig("development")
	cfg.AuthRateLimitPerMinute = 3
	a := startAPI(t, cfg)

	for i := 1; i <= 5; i++ {
		r := a.call("POST", "/api/v1/auth/login", "", nil,
			map[string]string{"email": "nobody@example.com", "password": "WrongPass999"})
		if i <= 3 {
			a.expect(r, 401, "INVALID_CREDENTIALS")
		} else {
			a.expect(r, 429, "RATE_LIMITED")
			if r.Header.Get("Retry-After") == "" {
				t.Error("a 429 answer must have a Retry-After header")
			}
		}
	}
}

func TestAPILedgerIsAppendOnly(t *testing.T) {
	a := startAPI(t, testConfig("development"))
	u := a.newUser()
	a.fund(u, 1000) // creates ledger entries for this wallet

	ctx := context.Background()
	if _, err := a.pool.Exec(ctx,
		`UPDATE ledger_entries SET amount_minor = amount_minor + 1 WHERE wallet_id = $1::uuid`, u.WalletID); err == nil {
		t.Error("UPDATE on the ledger must be refused by the database")
	}
	if _, err := a.pool.Exec(ctx,
		`DELETE FROM ledger_entries WHERE wallet_id = $1::uuid`, u.WalletID); err == nil {
		t.Error("DELETE on the ledger must be refused by the database")
	}
	if b := a.balance(u); b != 1000 {
		t.Errorf("balance should be untouched, got %d", b)
	}
}

func TestAPIReconciliationAfterMixedActivity(t *testing.T) {
	a := startAPI(t, testConfig("development"))
	x, y, z := a.newUser(), a.newUser(), a.newUser()
	a.fund(x, 50000)
	a.fund(y, 20000)

	a.expect(a.send(x, y.WalletID, 12345, uniqueKey("rec")), 201, "")
	a.expect(a.send(y, z.WalletID, 30000, uniqueKey("rec")), 201, "")
	a.expect(a.send(z, x.WalletID, 99999999, uniqueKey("rec")), 422, "INSUFFICIENT_FUNDS")

	// Transfers only move money around: the total stays 70000
	if total := a.balance(x) + a.balance(y) + a.balance(z); total != 70000 {
		t.Errorf("total money must stay 70000, got %d", total)
	}
	if n := testutil.ReconcileMismatches(t, a.pool); n != 0 {
		t.Errorf("reconciliation found %d wallets that do not match the ledger", n)
	}
	if n := testutil.UnbalancedLedgerTransactions(t, a.pool); n != 0 {
		t.Errorf("found %d ledger transactions that do not add up to 0", n)
	}
}
