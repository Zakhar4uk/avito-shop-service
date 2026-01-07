package service

import (
	"balance-service/internal/dto"
	"balance-service/internal/middleware"
	"balance-service/internal/model"
	"balance-service/internal/repository"
	"context"
	"database/sql"
	"errors"
	"log"
)

var (
	ErrInvalidAmount     = errors.New("amount must be positive")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrSameUser          = errors.New("cannot transfer to the same user")
	ErrUserNotFound      = errors.New("user not found")
)

type BalanceService struct {
	repo repository.BalanceRepository
}

func NewBalanceService(repo repository.BalanceRepository) *BalanceService {
	return &BalanceService{repo: repo}
}

func (s *BalanceService) GetBalance(ctx context.Context, userID int64) (dto.BalanceResponse, error) {
	requestID := middleware.GetRequestID(ctx)
	log.Printf(
		"[req_id=%s] fetching balance for user=%d",
		requestID,
		userID,
	)
	b, ok := s.repo.Get(userID)
	if !ok {
		return dto.BalanceResponse{}, ErrUserNotFound
	}
	return dto.BalanceResponse{
		UserID: b.UserID,
		Amount: b.Amount,
	}, nil
}

func (s *BalanceService) Deposit(userID int64, amount int64) (model.Balance, error) {
	if amount <= 0 {
		return model.Balance{}, ErrInvalidAmount
	}

	b, err := s.repo.Deposit(userID, amount)
	if err != nil {
		return model.Balance{}, err
	}
	return *b, nil
}

func (s *BalanceService) Withdraw(userID int64, amount int64) (model.Balance, error) {
	if amount <= 0 {
		return model.Balance{}, ErrInvalidAmount
	}

	b, ok := s.repo.Get(userID)
	if !ok {
		return model.Balance{}, ErrUserNotFound
	}
	if b.Amount < amount {
		return model.Balance{}, ErrInsufficientFunds
	}

	b2, err := s.repo.Withdraw(userID, amount)
	if err == sql.ErrNoRows {
		return model.Balance{}, ErrInsufficientFunds
	}
	if err != nil {
		return model.Balance{}, ErrUserNotFound
	}
	return *b2, nil
}

func (s *BalanceService) Transfer(fromID, toID int64, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if fromID == toID {
		return ErrSameUser
	}
	from, ok := s.repo.Get(fromID)
	if !ok {
		return ErrUserNotFound
	}

	if from.Amount < amount {
		return ErrInsufficientFunds
	}

	if _, ok := s.repo.Get(toID); !ok {
		return ErrUserNotFound
	}
	err := s.repo.Transfer(fromID, toID, amount)

	if err == repository.ErrNotFound {
		return ErrUserNotFound
	}
	if err == repository.ErrInsufficientFunds {
		return ErrInsufficientFunds
	}
	if err != nil {
		return err
	}
	return nil
}

func (s *BalanceService) GetInfo(ctx context.Context, userID int64) (*dto.InfoResponse, error) {
	balance, ok := s.repo.Get(userID)
	if !ok {
		return nil, ErrUserNotFound
	}

	return &dto.InfoResponse{
		Coins:     balance.Amount,
		Inventory: []dto.InventoryItem{},
		CoinHistory: dto.CoinHistory{
			Received: []dto.CoinTransfer{},
			Sent:     []dto.CoinTransfer{},
		},
	}, nil
}
