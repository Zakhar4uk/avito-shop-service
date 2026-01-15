package repository

import (
	"balance-service/internal/errors"
	"balance-service/internal/model"
	"context"
	"database/sql"
	"fmt"
)

// ========== КОНСТРУКТОРЫ ==========

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

// ========== ВСПОМОГАТЕЛЬНЫЕ МЕТОДЫ ==========

// getExecutor - выбирает транзакцию или обычное соединение
func (r *PostgresUserRepository) getExecutor(ctx context.Context) sqlExecutor {
	if tx, ok := ctx.Value("tx").(*sql.Tx); ok {
		return tx
	}
	return r.db
}

// ========== ОСНОВНЫЕ МЕТОДЫ ПОЛЬЗОВАТЕЛЯ ==========

func (r *PostgresUserRepository) GetByID(id int64) (*model.User, error) {
	var u model.User
	err := r.db.QueryRow(`
		SELECT id, username, password_hash, coins
		FROM users
		WHERE id = $1
	`, id).Scan(&u.ID, &u.UserName, &u.PasswordHash, &u.Coins)

	if err == sql.ErrNoRows {
		return nil, errors.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return &u, nil
}

func (r *PostgresUserRepository) GetByUsername(username string) (*model.User, error) {
	var u model.User
	err := r.db.QueryRow(`
		SELECT id, username, password_hash, coins 
		FROM users
		WHERE username = $1
	`, username).Scan(&u.ID, &u.UserName, &u.PasswordHash, &u.Coins)

	if err == sql.ErrNoRows {
		return nil, errors.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	return &u, nil
}

func (r *PostgresUserRepository) Create(u *model.User) error {
	return r.db.QueryRow(`
		INSERT INTO users (username, password_hash, coins) 
		VALUES ($1, $2, $3)
		RETURNING id
	`, u.UserName, u.PasswordHash, u.Coins).Scan(&u.ID)
}

// ========== ОПЕРАЦИИ С МОНЕТАМИ ==========

func (r *PostgresUserRepository) AddCoins(userID int64, amount int64) (int64, error) {
	var exists bool
	err := r.db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)
	`, userID).Scan(&exists)

	if err != nil {
		return 0, fmt.Errorf("check user exists: %w", err)
	}

	if !exists {
		return 0, errors.ErrUserNotFound
	}

	var coins int64
	err = r.db.QueryRow(`
		UPDATE users
		SET coins = coins + $1
		WHERE id = $2
		RETURNING coins
	`, amount, userID).Scan(&coins)

	if err == sql.ErrNoRows {
		return 0, errors.ErrUserNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("add coins: %w", err)
	}

	return coins, nil
}

func (r *PostgresUserRepository) SubtractCoins(userID int64, amount int64) (int64, error) {
	var exists bool
	err := r.db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)
	`, userID).Scan(&exists)

	if err != nil {
		return 0, fmt.Errorf("check user exists: %w", err)
	}

	if !exists {
		return 0, errors.ErrUserNotFound
	}

	var coins int64
	err = r.db.QueryRow(`
		UPDATE users
		SET coins = coins - $1
		WHERE id = $2 AND coins >= $1
		RETURNING coins
	`, amount, userID).Scan(&coins)

	if err == sql.ErrNoRows {
		return 0, errors.ErrInsufficientFunds
	}
	if err != nil {
		return 0, fmt.Errorf("subtract coins: %w", err)
	}

	return coins, nil
}

// SubtractCoinsTx - транзакционная версия (используется в методе Buy)
func (r *PostgresUserRepository) SubtractCoinsTx(ctx context.Context, userID int64, amount int64) (int64, error) {
	executor := r.getExecutor(ctx)

	var coins int64
	err := executor.QueryRowContext(ctx, `
		UPDATE users
		SET coins = coins - $1
		WHERE id = $2 AND coins >= $1
		RETURNING coins
	`, amount, userID).Scan(&coins)

	if err == sql.ErrNoRows {
		return 0, errors.ErrInsufficientFunds
	}
	if err != nil {
		return 0, fmt.Errorf("subtract coins tx: %w", err)
	}

	return coins, nil
}

// GetUserForUpdate - блокировка пользователя для транзакций (опционально)
func (r *PostgresUserRepository) GetUserForUpdate(ctx context.Context, userID int64) (*model.User, error) {
	executor := r.getExecutor(ctx)

	var u model.User
	err := executor.QueryRowContext(ctx, `
		SELECT id, username, password_hash, coins
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, userID).Scan(&u.ID, &u.UserName, &u.PasswordHash, &u.Coins)

	if err == sql.ErrNoRows {
		return nil, errors.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user for update: %w", err)
	}
	return &u, nil
}

// ========== ТРАНСФЕРЫ ==========

func (r *PostgresUserRepository) SendCoinsTx(ctx context.Context, fromID int64, toID int64, amount int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Списание у отправителя
	res, err := tx.Exec(`
		UPDATE users
		SET coins = coins - $1
		WHERE id = $2 AND coins >= $1
	`, amount, fromID)

	if err != nil {
		return fmt.Errorf("deduct from sender: %w", err)
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.ErrInsufficientFunds
	}

	// Начисление получателю
	res, err = tx.Exec(`
		UPDATE users
		SET coins = coins + $1
		WHERE id = $2
	`, amount, toID)

	if err != nil {
		return fmt.Errorf("add to receiver: %w", err)
	}

	rows, _ = res.RowsAffected()
	if rows == 0 {
		return errors.ErrUserNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// ========== ИНВЕНТАРЬ ==========

func (r *PostgresUserRepository) GetUserInventory(ctx context.Context, userID int64) ([]model.InventoryItem, error) {
	executor := r.getExecutor(ctx)

	rows, err := executor.QueryContext(ctx, `
		SELECT 
			um.item_name,
			um.quantity,
			m.price
		FROM user_merch um
		JOIN merch m ON um.item_name = m.name
		WHERE um.user_id = $1
		ORDER BY um.item_name
	`, userID)

	if err != nil {
		return nil, fmt.Errorf("query inventory: %w", err)
	}
	defer rows.Close()

	var items []model.InventoryItem
	for rows.Next() {
		var item model.InventoryItem
		if err := rows.Scan(&item.ItemName, &item.Quantity, &item.Price); err != nil {
			return nil, fmt.Errorf("scan inventory item: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return items, nil
}
