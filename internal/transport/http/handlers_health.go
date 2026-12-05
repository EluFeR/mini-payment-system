package httptransport

import (
	"context"
	"net/http"
	"time"

	"github.com/EluFeR/mini-payment-system/internal/transport/http/response"
)

// Pinger is anything that can check "is the database alive?". The real pool does.
type Pinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	db Pinger
}

func NewHealthHandler(db Pinger) *HealthHandler {
	return &HealthHandler{db: db}
}

// Healthz: "is the program alive?" It does not touch the database.
func (h *HealthHandler) Healthz(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Readyz: "can the program really work?" It checks the database.
func (h *HealthHandler) Readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		response.JSON(w, http.StatusServiceUnavailable, map[string]string{"status": "database_unavailable"})
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
