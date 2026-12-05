package httptransport

import (
	"net/http"
	"strconv"

	"github.com/EluFeR/mini-payment-system/internal/app/transfer"
	"github.com/EluFeR/mini-payment-system/internal/domain"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/middleware"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/response"
)

type TransferHandler struct {
	svc *transfer.Service
}

func NewTransferHandler(svc *transfer.Service) *TransferHandler {
	return &TransferHandler{svc: svc}
}

// Create: POST /api/v1/transfers. The handler only translates, the rules are elsewhere.
func (h *TransferHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(w, r)
	if !ok {
		return
	}

	var req createTransferRequest
	if err := decodeJSON(w, r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	t, replayed, err := h.svc.Create(r.Context(), userID, req.ReceiverWalletID, req.AmountMinor,
		req.Currency, r.Header.Get("Idempotency-Key"), middleware.RequestIDFromContext(r.Context()))
	if err != nil {
		response.Error(w, r, err)
		return
	}

	if replayed {
		w.Header().Set("Idempotent-Replayed", "true") // tells the caller: this is the saved answer
	}
	response.JSON(w, http.StatusCreated, toTransferDTO(t))
}

// Get: GET /api/v1/transfers/{id}
func (h *TransferHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(w, r)
	if !ok {
		return
	}
	t, err := h.svc.GetByID(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.JSON(w, http.StatusOK, toTransferDTO(t))
}

// List: GET /api/v1/transfers (unchanged from Day 3)
func (h *TransferHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(w, r)
	if !ok {
		return
	}

	limit := 0 // 0 = use the default
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			response.Error(w, r, domain.NewValidationError("limit must be a number from 1 to 100"))
			return
		}
		limit = n
	}

	page, err := h.svc.List(r.Context(), userID, limit, r.URL.Query().Get("cursor"))
	if err != nil {
		response.Error(w, r, err)
		return
	}

	out := transfersPageResponse{Items: []transferItemDTO{}}
	for _, t := range page.Items {
		out.Items = append(out.Items, toTransferItemDTO(t))
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	response.JSON(w, http.StatusOK, out)
}
