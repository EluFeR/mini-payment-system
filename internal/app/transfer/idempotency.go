package transfer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

const maxKeyLength = 100

// validateIdempotencyKey: required, 1 to 100 visible characters (no spaces).
func validateIdempotencyKey(key string) error {
	if key == "" {
		return domain.ErrIdempotencyKeyNeeded
	}
	if len(key) > maxKeyLength {
		return domain.NewValidationError("Idempotency-Key must be at most 100 characters")
	}
	for _, c := range key {
		if c < 33 || c > 126 {
			return domain.NewValidationError("Idempotency-Key may only contain visible characters, with no spaces")
		}
	}
	return nil
}

// hashRequest makes the "fingerprint" of a transfer request.
// Same receiver + amount + currency = same fingerprint.
// (The sender is not needed: the key is already scoped to the user.)
func hashRequest(receiverWalletID string, amountMinor int64, currency string) string {
	text := fmt.Sprintf("%s|%d|%s", receiverWalletID, amountMinor, currency)
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}
