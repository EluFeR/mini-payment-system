package httptransport

import (
	"net/http"

	"github.com/EluFeR/mini-payment-system/internal/app/wallet"
	"github.com/EluFeR/mini-payment-system/internal/domain"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/middleware"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/response"
)

type WalletHandler struct {
	svc *wallet.Service
}

func NewWalletHandler(svc *wallet.Service) *WalletHandler {
	return &WalletHandler{svc: svc}
}

// currentUser asks "who is calling?". If nobody, it answers 401 and returns false.
func currentUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	id, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, r, domain.ErrUnauthorized)
		return "", false
	}
	return id, true
}

func (h *WalletHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(w, r)
	if !ok {
		return
	}
	wallets, err := h.svc.List(r.Context(), userID)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	out := walletsResponse{Wallets: []walletDTO{}}
	for _, x := range wallets {
		out.Wallets = append(out.Wallets, walletDTO{ID: x.ID, Currency: x.Currency, Status: x.Status})
	}
	response.JSON(w, http.StatusOK, out)
}

func (h *WalletHandler) Balance(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(w, r)
	if !ok {
		return
	}
	wlt, err := h.svc.Balance(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, balanceResponse{
		WalletID: wlt.ID, BalanceMinor: wlt.BalanceMinor, Currency: wlt.Currency,
	})
}

// Fund is for development only (the router only adds it when APP_ENV=development).
func (h *WalletHandler) Fund(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req fundRequest
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, r, err)
		return
	}
	wlt, err := h.svc.Fund(r.Context(), userID, req.AmountMinor, middleware.RequestIDFromContext(r.Context()))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, balanceResponse{
		WalletID: wlt.ID, BalanceMinor: wlt.BalanceMinor, Currency: wlt.Currency,
	})
}
