package dto

type BalanceResponse struct {
	UserID int64 `json:"user_id"`
	Amount int64 `json:"amount"`
}
