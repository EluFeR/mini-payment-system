package transfer

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

// A cursor is just "time|id" scrambled into URL-safe text.
func encodeCursor(c domain.TransferCursor) string {
	raw := fmt.Sprintf("%d|%s", c.CreatedAt.UnixMicro(), c.ID)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(text string) (*domain.TransferCursor, error) {
	bad := domain.NewValidationError("cursor is not valid")

	raw, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return nil, bad
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return nil, bad
	}
	micros, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return nil, bad
	}
	if err := domain.ValidateUUID(parts[1]); err != nil {
		return nil, bad
	}
	return &domain.TransferCursor{CreatedAt: time.UnixMicro(micros).UTC(), ID: parts[1]}, nil
}
