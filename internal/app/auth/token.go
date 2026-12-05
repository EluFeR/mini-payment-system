package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/EluFeR/mini-payment-system/internal/domain"
)

const issuer = "mini-payment-system"

type TokenManager struct {
	secret []byte
	expiry time.Duration
}

func NewTokenManager(secret string, expiry time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), expiry: expiry}
}

// Create makes a signed token for a user.
// Claims: sub = user id, iat = issued at, exp = expires at, iss = issuer.
func (t *TokenManager) Create(userID string) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    issuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(t.expiry)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
}

// Verify checks the token and returns the user id inside it.
func (t *TokenManager) Verify(tokenString string) (string, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), // refuse any other signing method
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid || claims.Subject == "" {
		return "", domain.ErrUnauthorized
	}
	return claims.Subject, nil
}

// ExpiresInSeconds tells the client how long a token lives.
func (t *TokenManager) ExpiresInSeconds() int {
	return int(t.expiry.Seconds())
}
