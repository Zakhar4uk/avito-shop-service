package repository

import (
	"balance-service/internal/model"
	"database/sql"
)

type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) GetByUsername(username string) (*model.User, bool) {
	var u model.User
	err := r.db.QueryRow(`
	SELECT id, username, password_hash
	FROM users
	WHERE username = $1
	`, username).Scan(&u.ID, &u.UserName, &u.PasswordHash)
	if err == sql.ErrNoRows {
		return nil, false
	}

	if err != nil {
		return nil, false
	}
	return &u, true
}

func (r *PostgresUserRepository) Create(u *model.User) error {
	return r.db.QueryRow(`
		INSERT INTO users (username, password_hash)
		VALUES ($1, $2)
		RETURNING id
	`, u.UserName, u.PasswordHash).Scan(&u.ID)
}
