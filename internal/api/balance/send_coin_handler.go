package balance

import (
	"balance-service/internal/api/httputil"
	"balance-service/internal/api/middleware"
	"encoding/json"
	"net/http"
)

func (h *Handler) SendCoin(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.UserIDFromContext(r.Context())
	if err != nil {
		httputil.WriteError(w, err)
		return
	}

	// Поддерживаем оба варианта для обратной совместимости
	var req struct {
		ToUser     string `json:"toUser"`      // camelCase вариант
		ToUsername string `json:"to_username"` // snake_case вариант
		Amount     int64  `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, err)
		return
	}

	// Определяем получателя (приоритет у to_username если оба заданы)
	recipient := req.ToUsername
	if recipient == "" {
		recipient = req.ToUser
	}

	if recipient == "" {
		httputil.WriteError(w, err)
		return
	}

	if err := h.svc.SendCoin(
		r.Context(),
		userID,
		recipient,
		req.Amount,
	); err != nil {
		httputil.WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Coins sent successfully",
		"to_user": recipient,
		"amount":  req.Amount,
	})
}
