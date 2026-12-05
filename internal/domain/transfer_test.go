package domain

import "testing"

func wallet(id, user, currency, status string, balance int64) Wallet {
	return Wallet{ID: id, UserID: user, Type: WalletTypeUser, Currency: currency, Status: status, BalanceMinor: balance}
}

func TestCheckTransfer(t *testing.T) {
	abel := wallet("w1", "u1", "ETB", WalletActive, 1000)
	sara := wallet("w2", "u2", "ETB", WalletActive, 0)
	system := Wallet{ID: "sys", Type: WalletTypeSystem, Currency: "ETB", Status: WalletActive}

	cases := []struct {
		name     string
		sender   Wallet
		receiver Wallet
		amount   int64
		currency string
		want     *Error // nil means success
	}{
		{"valid transfer", abel, sara, 500, "ETB", nil},
		{"exactly the whole balance", abel, sara, 1000, "ETB", nil},
		{"self transfer", abel, abel, 100, "ETB", ErrSelfTransfer},
		{"to system wallet", abel, system, 100, "ETB", ErrNotFound},
		{"sender blocked", wallet("w1", "u1", "ETB", WalletBlocked, 1000), sara, 100, "ETB", ErrWalletBlocked},
		{"receiver blocked", abel, wallet("w2", "u2", "ETB", WalletBlocked, 0), 100, "ETB", ErrWalletBlocked},
		{"wallet currency differs", abel, wallet("w2", "u2", "USD", WalletActive, 0), 100, "ETB", ErrCurrencyMismatch},
		{"request currency differs", abel, sara, 100, "USD", ErrCurrencyMismatch},
		{"one santim too much", abel, sara, 1001, "ETB", ErrInsufficientFunds},
	}

	for _, c := range cases {
		amount, err := NewMoney(c.amount)
		if err != nil {
			t.Fatalf("%s: bad test amount", c.name)
		}
		got := CheckTransfer(c.sender, c.receiver, amount, c.currency)
		if c.want == nil {
			if got != nil {
				t.Errorf("%s: expected success, got %v", c.name, got)
			}
			continue
		}
		if got != c.want {
			t.Errorf("%s: expected %v, got %v", c.name, c.want, got)
		}
	}
}

func TestDirectionFor(t *testing.T) {
	tr := Transfer{SenderUserID: "u1", ReceiverUserID: "u2"}

	if d, ok := tr.DirectionFor("u1"); !ok || d != DirectionSent {
		t.Errorf("sender: got %q, %v", d, ok)
	}
	if d, ok := tr.DirectionFor("u2"); !ok || d != DirectionReceived {
		t.Errorf("receiver: got %q, %v", d, ok)
	}
	if _, ok := tr.DirectionFor("u3"); ok {
		t.Error("a stranger must not be a participant")
	}
	if _, ok := tr.DirectionFor(""); ok {
		t.Error("an empty user must not be a participant")
	}
}
