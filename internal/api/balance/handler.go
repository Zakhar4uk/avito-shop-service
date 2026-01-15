package balance

import (
	"balance-service/internal/service"
)

type Handler struct {
	svc *service.BalanceService
}

func NewHandler(svc *service.BalanceService) *Handler {
	return &Handler{svc: svc}
}