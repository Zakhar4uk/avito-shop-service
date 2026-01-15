package repository

import (
	"balance-service/internal/errors"
	"balance-service/internal/model"
	"context"
	"database/sql"
	"fmt"
)

// ========== КОНСТРУКТОР ==========

func NewPostgresMerchRepository(db *sql.DB) *PostgresMerchRepository {
	return &PostgresMerchRepository{db: db}
}

// ========== ВСПОМОГАТЕЛЬНЫЙ МЕТОД ==========

// getExecutor - выбирает транзакцию или обычное соединение
func (r *PostgresMerchRepository) getExecutor(ctx context.Context) sqlExecutor {
	if tx, ok := ctx.Value("tx").(*sql.Tx); ok {
		return tx
	}
	return r.db
}

// ========== ОСНОВНЫЕ МЕТОДЫ ==========

func (r *PostgresMerchRepository) GetByName(
	ctx context.Context,
	name string,
) (model.Item, error) {

	var item model.Item

	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, price
		FROM merch_items
		WHERE name = $1
	`, name).Scan(&item.ID, &item.Name, &item.Price)

	if err == sql.ErrNoRows {
		return model.Item{}, errors.ErrItemNotFound
	}
	if err != nil {
		return model.Item{}, err
	}

	return item, nil
}

func (r *PostgresMerchRepository) AddToUser(ctx context.Context, userID int64, item string) error {
	executor := r.getExecutor(ctx)

	_, err := executor.ExecContext(ctx, `
		INSERT INTO user_merch (user_id, item_name, quantity)
		VALUES ($1, $2, 1)
		ON CONFLICT (user_id, item_name)
		DO UPDATE SET quantity = user_merch.quantity + 1
	`, userID, item)

	if err != nil {
		return fmt.Errorf("add item to user: %w", err)
	}

	return nil
}

// ========== ДОПОЛНИТЕЛЬНЫЕ МЕТОДЫ (опционально) ==========

func (r *PostgresMerchRepository) GetAll(ctx context.Context) ([]model.Item, error) {
	executor := r.getExecutor(ctx)

	rows, err := executor.QueryContext(ctx, `
		SELECT name, price FROM merch ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("get all merch: %w", err)
	}
	defer rows.Close()

	var items []model.Item
	for rows.Next() {
		var item model.Item
		if err := rows.Scan(&item.Name, &item.Price); err != nil {
			return nil, fmt.Errorf("scan merch item: %w", err)
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *PostgresMerchRepository) GetByID(ctx context.Context, id int64) (model.Item, error) {
	executor := r.getExecutor(ctx)

	var item model.Item
	err := executor.QueryRowContext(ctx,
		`SELECT name, price FROM merch WHERE id = $1`,
		id,
	).Scan(&item.Name, &item.Price)

	if err == sql.ErrNoRows {
		return model.Item{}, errors.ErrMerchNotFound
	}
	if err != nil {
		return model.Item{}, fmt.Errorf("get merch by id: %w", err)
	}

	return item, nil
}
