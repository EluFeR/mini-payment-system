package transfer

import (
	"strings"
	"testing"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

func TestValidateIdempotencyKey(t *testing.T) {
	if err := validateIdempotencyKey(""); err != domain.ErrIdempotencyKeyNeeded {
		t.Errorf("empty key: got %v", err)
	}
	if err := validateIdempotencyKey(strings.Repeat("a", 101)); err == nil {
		t.Error("101 characters should be rejected")
	}
	if err := validateIdempotencyKey("has space"); err == nil {
		t.Error("a key with a space should be rejected")
	}
	if err := validateIdempotencyKey("7c9e6679-7425-40de-944b-e07fc1f90ae7"); err != nil {
		t.Errorf("a UUID should be accepted: %v", err)
	}
}

func TestHashRequest(t *testing.T) {
	a := hashRequest("wallet-1", 1000, "ETB")
	if a != hashRequest("wallet-1", 1000, "ETB") {
		t.Error("same request must give the same fingerprint")
	}
	if a == hashRequest("wallet-1", 1001, "ETB") {
		t.Error("different amount must change the fingerprint")
	}
	if a == hashRequest("wallet-2", 1000, "ETB") {
		t.Error("different receiver must change the fingerprint")
	}
	if a == hashRequest("wallet-1", 1000, "USD") {
		t.Error("different currency must change the fingerprint")
	}
}
