package repository

import (
	"balance-service/internal/model"
	"database/sql"
)

type PostgresBalanceRepository struct {
	db *sql.DB
}

func NewPostgresBalanceRepository(db *sql.DB) *PostgresBalanceRepository {
	return &PostgresBalanceRepository{db: db}
}

func (r *PostgresBalanceRepository) Get(userID int64) (*model.Balance, bool) {
	var balance model.Balance

	err := r.db.QueryRow(
		"SELECT user_id, amount FROM balances WHERE user_id = $1",
		userID,
	).Scan(&balance.UserID, &balance.Amount)

	if err == sql.ErrNoRows {
		return nil, false
	}

	if err != nil {
		return nil, false
	}

	return &balance, true
}

func (r *PostgresBalanceRepository) Deposit(userID int64, amount int64) (*model.Balance, error) {
	var balance model.Balance
	balance.UserID = userID

	err := r.db.QueryRow(`
        INSERT INTO balances (user_id, amount)
        VALUES ($1, $2)
        ON CONFLICT (user_id)
        DO UPDATE SET amount = balances.amount + EXCLUDED.amount
        RETURNING amount
    `, userID, amount).Scan(&balance.Amount)

	if err != nil {
		return nil, err
	}

	return &balance, nil
}

func (r *PostgresBalanceRepository) Withdraw(userID int64, amount int64) (*model.Balance, error) {
	var balance model.Balance
	balance.UserID = userID

	err := r.db.QueryRow(`
        UPDATE balances 
        SET amount = amount - $1 
        WHERE user_id = $2 AND amount >= $1
        RETURNING amount
    `, amount, userID).Scan(&balance.Amount)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}

	if err != nil {
		return nil, nil
	}

	return &balance, nil
}

func (r *PostgresBalanceRepository) Transfer(fromID, toID int64, amount int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	firstID, secondID := fromID, toID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}

	var dummy int64
	err = tx.QueryRow(
		"SELECT user_id FROM balances WHERE user_id = $1 FOR UPDATE",
		firstID,
	).Scan(&dummy)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}

	err = tx.QueryRow(
		"SELECT user_id FROM balances WHERE user_id = $1 FOR UPDATE",
		secondID,
	).Scan(&dummy)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	var balance int64
	err = tx.QueryRow(
		"SELECT amount FROM balances WHERE user_id = $1",
		fromID,
	).Scan(&balance)
	if err != nil {
		return err
	}

	if balance < amount {
		return ErrInsufficientFunds
	}
	_, err = tx.Exec(
		"UPDATE balances SET amount = amount - $1 WHERE user_id = $2",
		amount, fromID,
	)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"UPDATE balances SET amount = amount + $1 WHERE user_id = $2",
		amount, toID,
	)
	if err != nil {
		return err
	}

	return tx.Commit()

}
