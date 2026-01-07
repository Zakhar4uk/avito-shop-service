package repository

import (
	"balance-service/internal/model"
	"errors"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
)

type BalanceRepository interface {
	Get(userID int64) (*model.Balance, bool)
	Deposit(userID int64, amount int64) (*model.Balance, error)
	Withdraw(userID int64, amount int64) (*model.Balance, error)
	Transfer(fromID, toID int64, amount int64) error
}

type UserRepository interface {
	GetByID(id int64) (*model.User, error)
	GetByUsername(username string) (*model.User, error)
	Create(user *model.User) error
	AddCoins(userID int64, amount int64) (int64, error)
	SubtractCoins(userID int64, amount int64) (int64, error)
}
