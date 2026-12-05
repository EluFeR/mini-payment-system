package domain

import (
	"net/mail"
	"strings"
	"time"
)

const (
	UserActive  = "ACTIVE"
	UserBlocked = "BLOCKED"
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
	Status       string
	CreatedAt    time.Time
}

// NormalizeEmail trims spaces, makes it lowercase and checks the format.
func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		return "", NewValidationError("Email is not valid")
	}
	return email, nil
}

// ValidatePassword: at least 8 characters. Maximum 72 because bcrypt only reads 72 bytes.
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return NewValidationError("Password must be at least 8 characters")
	}
	if len(password) > 72 {
		return NewValidationError("Password must be at most 72 characters")
	}
	return nil
}
