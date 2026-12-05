package transfer

import (
	"testing"
	"time"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

func TestCursorRoundTrip(t *testing.T) {
	original := domain.TransferCursor{
		CreatedAt: time.Date(2026, 12, 2, 10, 30, 0, 123000, time.UTC),
		ID:        "11111111-1111-1111-1111-111111111111",
	}
	got, err := decodeCursor(encodeCursor(original))
	if err != nil {
		t.Fatal(err)
	}
	if !got.CreatedAt.Equal(original.CreatedAt) || got.ID != original.ID {
		t.Errorf("cursor changed: %+v vs %+v", got, original)
	}
}

func TestBadCursorRejected(t *testing.T) {
	for _, bad := range []string{"garbage", "!!!", "YWJj"} { // "YWJj" decodes to "abc"
		if _, err := decodeCursor(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
