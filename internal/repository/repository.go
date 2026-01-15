package repository

import (
	"balance-service/internal/model"
	"context"
	"database/sql"
)

// sqlExecutor - внутренний интерфейс для работы с БД/транзакциями
type sqlExecutor interface {
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
}

// ========== ОСНОВНЫЕ ИНТЕРФЕЙСЫ ==========

// UserRepository - работа с пользователями
type UserRepository interface {
	// Основные методы
	GetByID(id int64) (*model.User, error)
	GetByUsername(username string) (*model.User, error)
	Create(user *model.User) error

	// Операции с монетами
	AddCoins(userID int64, amount int64) (int64, error)
	SubtractCoins(userID int64, amount int64) (int64, error)

	// Транзакционные методы
	SendCoinsTx(ctx context.Context, fromID, toID, amount int64) error
	SubtractCoinsTx(ctx context.Context, userID int64, amount int64) (int64, error)

	// Инвентарь
	GetUserInventory(ctx context.Context, userID int64) ([]model.InventoryItem, error)

}

// MerchRepository - работа с товарами
type MerchRepository interface {
	GetByName(ctx context.Context, name string) (model.Item, error)
	AddToUser(ctx context.Context, userID int64, item string) error
}

// TxManager - управление транзакциями
type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// ========== СТРУКТУРЫ ==========

// PostgresUserRepository - реализация UserRepository для PostgreSQL
type PostgresUserRepository struct {
	db *sql.DB
}

// PostgresMerchRepository - реализация MerchRepository для PostgreSQL
type PostgresMerchRepository struct {
	db *sql.DB
}

// TxManagerImpl - реализация TxManager
type TxManagerImpl struct {
	db *sql.DB
}
