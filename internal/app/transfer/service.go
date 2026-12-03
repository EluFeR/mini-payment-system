package transfer

import (
	"context"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

type Repository interface {
	ListForUser(ctx context.Context, userID string, cursor *domain.TransferCursor, limit int) ([]domain.Transfer, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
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
