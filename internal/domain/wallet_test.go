package domain

import "testing"

func TestWalletHelpers(t *testing.T) {
	user := Wallet{Type: WalletTypeUser, Status: WalletActive}
	if !user.IsActive() || user.IsSystem() {
		t.Error("active user wallet misreported")
	}

	system := Wallet{Type: WalletTypeSystem, Status: WalletActive}
	if !system.IsSystem() {
		t.Error("system wallet should be reported as system")
	}

	blocked := Wallet{Type: WalletTypeUser, Status: WalletBlocked}
	if blocked.IsActive() {
		t.Error("blocked wallet must not be active")
	}
}
