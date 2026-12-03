package wallet

import (
	"context"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

// MaxFundingMinor is the biggest test funding in one request: 1,000,000.00 ETB.
const MaxFundingMinor = 100_000_000

type Repository interface {
	ListByUser(ctx context.Context, userID string) ([]domain.Wallet, error)
	GetByID(ctx context.Context, id string) (domain.Wallet, error)
	Fund(ctx context.Context, userID string, amount domain.Money, requestID string) (domain.Wallet, error)
}

type Service struct {
	repo       Repository
	devFunding bool // true only when APP_ENV=development
}

func NewService(repo Repository, devFunding bool) *Service {
	return &Service{repo: repo, devFunding: devFunding}
}

func (s *Service) List(ctx context.Context, userID string) ([]domain.Wallet, error) {
	return s.repo.ListByUser(ctx, userID)
}

// Balance returns a wallet, but ONLY if it belongs to the user asking.
func (s *Service) Balance(ctx context.Context, userID, walletID string) (domain.Wallet, error) {
	if err := domain.ValidateUUID(walletID); err != nil {
		return domain.Wallet{}, err
	}
	w, err := s.repo.GetByID(ctx, walletID)
	if err != nil {
		return domain.Wallet{}, err
	}
	if w.UserID != userID { // also true for the system wallet (its UserID is empty)
		return domain.Wallet{}, domain.ErrForbidden
	}
	return w, nil
}

// Fund gives test money to the user's own wallet. Development only.
func (s *Service) Fund(ctx context.Context, userID string, amountMinor int64, requestID string) (domain.Wallet, error) {
	if !s.devFunding {
		return domain.Wallet{}, domain.ErrNotFound // behaves as if it does not exist
	}
	if amountMinor > MaxFundingMinor {
		return domain.Wallet{}, domain.NewValidationError("Funding amount is too large for a test")
	}
	amount, err := domain.NewMoney(amountMinor)
	if err != nil {
		return domain.Wallet{}, err
	}
	return s.repo.Fund(ctx, userID, amount, requestID)
}
