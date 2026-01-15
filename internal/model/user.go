package model

type User struct {
	ID           int64
	UserName     string
	PasswordHash string
	Coins        int64
}
