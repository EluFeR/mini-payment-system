package httptransport

import (
	"encoding/json"
	"net/http"

	"github.com/EluFeR/mini-payment-system/internal/app/auth"
	"github.com/EluFeR/mini-payment-system/internal/domain"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/middleware"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/response"
)

type AuthHandler struct {
	svc    *auth.Service
	tokens *auth.TokenManager
}

func NewAuthHandler(svc *auth.Service, tokens *auth.TokenManager) *AuthHandler {
	return &AuthHandler{svc: svc, tokens: tokens}
}

// ---- Request and response shapes ----

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerResponse struct {
	User   registerUser   `json:"user"`
	Wallet registerWallet `json:"wallet"`
}
type registerUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}
type registerWallet struct {
	ID       string `json:"id"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type meResponse struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

// ---- Handlers: they only translate. No business rules here. ----

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	user, wallet, err := h.svc.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.JSON(w, http.StatusCreated, registerResponse{
		User:   registerUser{ID: user.ID, Email: user.Email},
		Wallet: registerWallet{ID: wallet.ID, Currency: wallet.Currency, Status: wallet.Status},
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	token, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.JSON(w, http.StatusOK, loginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   h.tokens.ExpiresInSeconds(),
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, r, domain.ErrUnauthorized)
		return
	}

	user, err := h.svc.Me(r.Context(), userID)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.JSON(w, http.StatusOK, meResponse{ID: user.ID, Email: user.Email, Status: user.Status})
}

// decodeJSON reads the request body safely (max 1 MB, no unknown fields).
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return domain.NewValidationError("Request body is missing or not valid JSON")
	}
	return nil
}
