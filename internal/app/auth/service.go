package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

// UserRepository lists what the auth service needs from the database.
// The real code is in internal/repository/postgres. This keeps layers separate.
type UserRepository interface {
	CreateUserWithWallet(ctx context.Context, email, passwordHash, currency string) (domain.User, domain.Wallet, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
}

type Service struct {
	users    UserRepository
	tokens   *TokenManager
	currency string
}

func NewService(users UserRepository, tokens *TokenManager, currency string) *Service {
	return &Service{users: users, tokens: tokens, currency: currency}
}

func (s *Service) Register(ctx context.Context, email, password string) (domain.User, domain.Wallet, error) {
	email, err := domain.NormalizeEmail(email)
	if err != nil {
		return domain.User{}, domain.Wallet{}, err
	}
	if err := domain.ValidatePassword(password); err != nil {
		return domain.User{}, domain.Wallet{}, err
	}

	hash, err := HashPassword(password)
	if err != nil {
		return domain.User{}, domain.Wallet{}, err
	}
	return s.users.CreateUserWithWallet(ctx, email, hash, s.currency)
}

// Login returns a token. For ANY failure we say "wrong email or password",
// so attackers can't learn which emails exist.
func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return "", domain.ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	if !CheckPassword(user.PasswordHash, password) || user.Status != domain.UserActive {
		return "", domain.ErrInvalidCredentials
	}
	return s.tokens.Create(user.ID)
}

func (s *Service) Me(ctx context.Context, userID string) (domain.User, error) {
	return s.users.GetByID(ctx, userID)
}
