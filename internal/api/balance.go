package api

import (
	"balance-service/internal/middleware"
	"balance-service/internal/service"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc *service.BalanceService
}

func NewHandler(svc *service.BalanceService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {

	idStr := chi.URLParam(r, "userID")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		WriteError(w, err)
		return
	}

	balance, err := h.svc.GetBalance(r.Context(), userID)
	if err != nil {
		WriteError(w, err)
		return
	}
	json.NewEncoder(w).Encode(balance)
}

func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID int64 `json:"user_id"`
		Amount int64 `json:"amount"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		WriteError(w, err)
		return
	}

	balance, err := h.svc.Deposit(req.UserID, req.Amount)
	if err != nil {
		WriteError(w, err)
		return
	}
	json.NewEncoder(w).Encode(balance)

}

func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {

	var req struct {
		UserID int64 `json:"user_id"`
		Amount int64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, err)
		return
	}
	balance, err := h.svc.Withdraw(req.UserID, req.Amount)
	if err != nil {
		WriteError(w, err)
		return
	}
	json.NewEncoder(w).Encode(balance)

}

func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FromID int64 `json:"from_id"`
		ToID   int64 `json:"to_id"`
		Amount int64 `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, err)
		return
	}
	err := h.svc.Transfer(req.FromID, req.ToID, req.Amount)
	if err != nil {
		WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.UserIDFromContext(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}

	info, err := h.svc.GetInfo(r.Context(), userID)
	if err != nil {
		WriteError(w, err)
		return
	}

	json.NewEncoder(w).Encode(info)
}
