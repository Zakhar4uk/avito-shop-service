package balance

import (
	"balance-service/internal/api/httputil"
	"balance-service/internal/api/middleware"
	"encoding/json"
	"net/http"
)

func (h *Handler) SubtractCoins(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.UserIDFromContext(r.Context())
	if err != nil {
		httputil.WriteError(w, err)
		return
	}

	var req struct {
		Amount int64 `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, err)
		return
	}

	info, err := h.svc.SubtractCoins(userID, req.Amount)
	if err != nil {
		httputil.WriteError(w, err)
		return
	}

	json.NewEncoder(w).Encode(info)
}
