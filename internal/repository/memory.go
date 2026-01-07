package repository

import (
	"balance-service/internal/model"
	"sync"
)

type MemoryBalanceRepository struct {
	mu       sync.Mutex
	balances map[int64]*model.Balance
}

func NewMemoryBalanceRepository() *MemoryBalanceRepository {
	return &MemoryBalanceRepository{
		balances: make(map[int64]*model.Balance),
	}
}

func (r *MemoryBalanceRepository) Get(userID int64) (*model.Balance, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	b, ok := r.balances[userID]
	return b, ok
}

func (r *MemoryBalanceRepository) Deposit(userID int64, amount int64) (*model.Balance, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	b, ok := r.balances[userID]

	if !ok {
		b = &model.Balance{UserID: userID}
		r.balances[userID] = b
	}

	b.Amount += amount
	return b, nil
}

func (r *MemoryBalanceRepository) Withdraw(userID int64, amount int64) (*model.Balance, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	b, ok := r.balances[userID]
	if !ok {
		return nil, nil
	}

	b.Amount -= amount
	return b, nil
}
