package domain

// Error is a "safe" error with a stable code that we can show to users.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

var (
	ErrUnauthorized         = &Error{"UNAUTHORIZED", "Missing, invalid or expired token"}
	ErrInvalidCredentials   = &Error{"INVALID_CREDENTIALS", "Wrong email or password"}
	ErrEmailAlreadyUsed     = &Error{"EMAIL_ALREADY_USED", "This email is already registered"}
	ErrNotFound             = &Error{"NOT_FOUND", "Resource not found"}
	ErrForbidden            = &Error{"FORBIDDEN", "You do not have access to this resource"}
	ErrInvalidAmount        = &Error{"INVALID_AMOUNT", "Amount must be a whole number greater than 0"}
	ErrInsufficientFunds    = &Error{"INSUFFICIENT_FUNDS", "Wallet balance is too low"}
	ErrWalletBlocked        = &Error{"WALLET_BLOCKED", "Sender or receiver wallet is blocked"}
	ErrCurrencyMismatch     = &Error{"CURRENCY_MISMATCH", "Wallet currencies do not match"}
	ErrSelfTransfer         = &Error{"SELF_TRANSFER_NOT_ALLOWED", "You cannot send money to the same wallet"}
	ErrIdempotencyConflict  = &Error{"IDEMPOTENCY_CONFLICT", "This key was already used with a different request"}
	ErrIdempotencyKeyNeeded = &Error{"IDEMPOTENCY_KEY_REQUIRED", "The Idempotency-Key header is required"}
	ErrRateLimited          = &Error{"RATE_LIMITED", "Too many requests, please try again later"}
)

// NewValidationError makes a VALIDATION_ERROR with a custom message.
func NewValidationError(message string) *Error {
	return &Error{Code: "VALIDATION_ERROR", Message: message}
}
