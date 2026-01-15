// internal/api/balance/buy_merch_handler.go
package balance

import (
	"balance-service/internal/api/httputil"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) Buy(w http.ResponseWriter, r *http.Request) {
	// 1. Получаем userID из контекста
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Получаем название товара
	itemName := chi.URLParam(r, "item")
	if itemName == "" {
		http.Error(w, "Item name is required", http.StatusBadRequest)
		return
	}

	// 3. Вызываем сервис
	err := h.svc.Buy(r.Context(), userID, itemName)
	if err != nil {
		httputil.WriteError(w, err)
		return
	}

	// 4. Успешный ответ (пустое тело, 200 OK)
	w.WriteHeader(http.StatusOK)
}
