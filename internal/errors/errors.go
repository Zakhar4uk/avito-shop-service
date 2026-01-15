package errors

import "errors"

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInsufficientFunds  = errors.New("insufficient funds")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrInvalidAmount      = errors.New("amount must be positive")
	ErrSameUser           = errors.New("cannot transfer to the same user")
	ErrNegativeBalance    = errors.New("resulting balance cannot be negative")
	ErrMerchNotFound      = errors.New("merch not found")
	ErrItemNotFound       = errors.New("merch item not found")
)
