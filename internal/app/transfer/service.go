package transfer

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Repository lists what this service needs from the database.
type Repository interface {
	ListForUser(ctx context.Context, userID string, cursor *domain.TransferCursor, limit int) ([]domain.Transfer, error)
	Create(ctx context.Context, userID, receiverWalletID string, amount domain.Money, currency, requestID string) (domain.Transfer, error)
	GetByID(ctx context.Context, id string) (domain.Transfer, error)
	RecordFailure(ctx context.Context, userID, code, requestID string) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create validates the input, moves the money, and records failures.
func (s *Service) Create(ctx context.Context, userID, receiverWalletID string, amountMinor int64, currency, requestID string) (domain.Transfer, error) {
	t, err := s.create(ctx, userID, receiverWalletID, amountMinor, currency, requestID)
	if err != nil {
		// Only expected business errors are recorded (not crashes)
		var de *domain.Error
		if errors.As(err, &de) {
			if rerr := s.repo.RecordFailure(ctx, userID, de.Code, requestID); rerr != nil {
				slog.Warn("could not record failed transfer", "request_id", requestID, "error", rerr)
			}
		}
		return domain.Transfer{}, err
	}
	return t, nil
}

func (s *Service) create(ctx context.Context, userID, receiverWalletID string, amountMinor int64, currency, requestID string) (domain.Transfer, error) {
	receiverWalletID = strings.ToLower(strings.TrimSpace(receiverWalletID))
	if err := domain.ValidateUUID(receiverWalletID); err != nil {
		return domain.Transfer{}, domain.NewValidationError("receiver_wallet_id is not a valid UUID")
	}

	amount, err := domain.NewMoney(amountMinor)
	if err != nil {
		return domain.Transfer{}, err
	}

	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		return domain.Transfer{}, domain.NewValidationError("currency is required")
	}

	return s.repo.Create(ctx, userID, receiverWalletID, amount, currency, requestID)
}

// GetByID returns a transfer, but ONLY to the sender or the receiver.
func (s *Service) GetByID(ctx context.Context, userID, id string) (domain.Transfer, error) {
	id = strings.ToLower(strings.TrimSpace(id))
	if err := domain.ValidateUUID(id); err != nil {
		return domain.Transfer{}, err
	}
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Transfer{}, err
	}
	direction, ok := t.DirectionFor(userID)
	if !ok {
		return domain.Transfer{}, domain.ErrForbidden
	}
	t.Direction = direction
	return t, nil
}

// Page is one page of history. NextCursor is empty when there are no more pages.
type Page struct {
	Items      []domain.Transfer
	NextCursor string
}

// List returns one page of the user's transfer history, newest first.
// limit 0 means "use the default".
func (s *Service) List(ctx context.Context, userID string, limit int, cursorText string) (Page, error) {
	if limit == 0 {
		limit = DefaultLimit
	}
	if limit < 0 || limit > MaxLimit {
		return Page{}, domain.NewValidationError("limit must be between 1 and 100")
	}

	var cursor *domain.TransferCursor
	if cursorText != "" {
		c, err := decodeCursor(cursorText)
		if err != nil {
			return Page{}, err
		}
		cursor = c
	}

	// Ask for ONE extra item. If it exists, we know there is a next page.
	items, err := s.repo.ListForUser(ctx, userID, cursor, limit+1)
	if err != nil {
		return Page{}, err
	}

	page := Page{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		page.NextCursor = encodeCursor(domain.TransferCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	return page, nil
}