// internal/api/balance/info_handler.go
package balance

import (
	"balance-service/internal/api/httputil"
	"balance-service/internal/api/middleware"
	"encoding/json"
	"net/http"
)

func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.UserIDFromContext(r.Context())
	if err != nil {
		httputil.WriteError(w, err)
		return
	}

	info, err := h.svc.GetInfo(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, err)
		return
	}

	json.NewEncoder(w).Encode(info)
}
