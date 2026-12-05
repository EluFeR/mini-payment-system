package auth

import (
	"testing"
	"time"
)

func TestTokenRoundTrip(t *testing.T) {
	tm := NewTokenManager("a-very-long-test-secret-123", 15*time.Minute)

	token, err := tm.Create("user-123")
	if err != nil {
		t.Fatal(err)
	}
	id, err := tm.Verify(token)
	if err != nil || id != "user-123" {
		t.Errorf("expected user-123, got %q, %v", id, err)
	}
}

func TestTokenWrongSecretRejected(t *testing.T) {
	a := NewTokenManager("secret-number-one-long-enough", time.Minute)
	b := NewTokenManager("secret-number-two-long-enough", time.Minute)

	token, _ := a.Create("user-123")
	if _, err := b.Verify(token); err == nil {
		t.Error("token signed with another secret must be rejected")
	}
}

func TestTokenExpiredRejected(t *testing.T) {
	tm := NewTokenManager("a-very-long-test-secret-123", -time.Minute) // already expired
	token, _ := tm.Create("user-123")
	if _, err := tm.Verify(token); err == nil {
		t.Error("expired token must be rejected")
	}
}

func TestGarbageTokenRejected(t *testing.T) {
	tm := NewTokenManager("a-very-long-test-secret-123", time.Minute)
	if _, err := tm.Verify("not-a-token"); err == nil {
		t.Error("garbage must be rejected")
	}
}
