// internal/service/balance.go
package service

import (
	"balance-service/internal/dto"
	"balance-service/internal/errors"
	"balance-service/internal/repository"
	"context"
	"fmt"
)

type BalanceService struct {
	users repository.UserRepository
	merch repository.MerchRepository
	tx    repository.TxManager
}

func NewBalanceService(
	users repository.UserRepository,
	merch repository.MerchRepository,
	tx repository.TxManager,
) *BalanceService {
	return &BalanceService{
		users: users,
		merch: merch,
		tx:    tx,
	}
}

// internal/service/balance.go
func (s *BalanceService) GetInfo(ctx context.Context, userID int64) (*dto.InfoResponse, error) {
	// 1. Получаем пользователя
	user, err := s.users.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	// 2. Получаем инвентарь
	inventoryItems, err := s.users.GetUserInventory(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get inventory: %w", err)
	}

	// 3. Конвертируем в DTO
	inventory := make([]dto.InventoryItem, len(inventoryItems))
	for i, item := range inventoryItems {
		inventory[i] = dto.InventoryItem{
			Name:     item.ItemName,
			Quantity: item.Quantity,
			Price:    item.Price,
		}
	}

	// TODO: Получить историю транзакций
	return &dto.InfoResponse{
		Coins:     user.Coins,
		Inventory: inventory,
		CoinHistory: dto.CoinHistory{
			Received: []dto.CoinTransfer{},
			Sent:     []dto.CoinTransfer{},
		},
	}, nil
}

func (s *BalanceService) AddCoins(userID int64, amount int64) (*dto.InfoResponse, error) {
	if amount <= 0 {
		return nil, errors.ErrInvalidAmount
	}

	newCoins, err := s.users.AddCoins(userID, amount)
	if err != nil {
		return nil, err
	}

	return &dto.InfoResponse{
		Coins:       newCoins,
		Inventory:   []dto.InventoryItem{},
		CoinHistory: dto.CoinHistory{},
	}, nil
}

func (s *BalanceService) SubtractCoins(userID int64, amount int64) (*dto.InfoResponse, error) {
	if amount <= 0 {
		return nil, errors.ErrInvalidAmount
	}

	newCoins, err := s.users.SubtractCoins(userID, amount)
	if err != nil {
		return nil, err
	}

	return &dto.InfoResponse{
		Coins:       newCoins,
		Inventory:   []dto.InventoryItem{},
		CoinHistory: dto.CoinHistory{},
	}, nil
}

func (s *BalanceService) SendCoin(ctx context.Context, fromUserID int64, toUsername string, amount int64) error {
	if amount <= 0 {
		return errors.ErrInvalidAmount
	}

	fromUser, err := s.users.GetByID(fromUserID)
	if err != nil {
		return err
	}

	toUser, err := s.users.GetByUsername(toUsername)
	if err != nil {
		return err
	}

	if fromUser.ID == toUser.ID {
		return errors.ErrSameUser
	}

	return s.users.SendCoinsTx(ctx, fromUser.ID, toUser.ID, amount)
}

func (s *BalanceService) Buy(ctx context.Context, userID int64, itemName string) error {
	return s.tx.Do(ctx, func(ctx context.Context) error {
		// 1. Получаем товар
		item, err := s.merch.GetByName(ctx, itemName)
		if err != nil {
			return fmt.Errorf("get item: %w", err) // ErrMerchNotFound
		}

		// 2. Атомарно списываем средства (внутри транзакции)
		_, err = s.users.SubtractCoinsTx(ctx, userID, item.Price)
		if err != nil {
			return fmt.Errorf("subtract coins: %w", err) // ErrInsufficientFunds
		}

		// 3. Добавляем товар пользователю
		if err := s.merch.AddToUser(ctx, userID, item.Name); err != nil {
			return fmt.Errorf("add to inventory: %w", err)
		}

		return nil
	})
}
