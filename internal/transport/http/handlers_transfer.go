package httptransport

import (
	"net/http"
	"strconv"

	"github.com/EluFeR/mini-payment-system/internal/app/transfer"
	"github.com/EluFeR/mini-payment-system/internal/domain"
	"github.com/EluFeR/mini-payment-system/internal/transport/http/response"
)

type TransferHandler struct {
	svc *transfer.Service
}

func NewTransferHandler(svc *transfer.Service) *TransferHandler {
	return &TransferHandler{svc: svc}
}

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