package repository

import (
	"context"
	"database/sql"
	"fmt"
)

// ========== КОНСТРУКТОР ==========

func NewTxManager(db *sql.DB) *TxManagerImpl {
	return &TxManagerImpl{db: db}
}

// ========== РЕАЛИЗАЦИЯ ==========

func (m *TxManagerImpl) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	// Начинаем транзакцию
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// Гарантируем откат при панике
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p) // Пробрасываем панику дальше
		}
	}()

	// Создаем контекст с транзакцией
	// Репозитории будут проверять ctx.Value("tx") и использовать транзакцию
	txCtx := context.WithValue(ctx, "tx", tx)

	// Выполняем переданную функцию
	if err := fn(txCtx); err != nil {
		// Ошибка в бизнес-логике → откатываем
		tx.Rollback()
		return err
	}

	// Все успешно → коммитим
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// ========== ДОПОЛНИТЕЛЬНЫЕ МЕТОДЫ (опционально) ==========

func (m *TxManagerImpl) DoWithOptions(
	ctx context.Context,
	opts *sql.TxOptions,
	fn func(ctx context.Context) error,
) error {
	tx, err := m.db.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("begin transaction with options: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	txCtx := context.WithValue(ctx, "tx", tx)

	if err := fn(txCtx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}
