package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"balance-service/internal/dto"
	"balance-service/internal/middleware"
	"balance-service/internal/service"
)

func WriteError(w http.ResponseWriter, err error) {
	var status int
	var code string
	var message string

	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var numErr *strconv.NumError

	switch {
	case errors.As(err, &syntaxErr):
		status = http.StatusBadRequest
		code = "INVALID_JSON"
		message = "invalid json syntax"

	case errors.As(err, &typeErr):
		status = http.StatusBadRequest
		code = "INVALID_JSON_TYPE"
		message = "invalid json field type"

	case errors.Is(err, io.EOF):
		status = http.StatusBadRequest
		code = "INVALID_JSON"
		message = "empty request body"

	case errors.As(err, &numErr):
		status = http.StatusBadRequest
		code = "INVALID_NUMBER"
		message = "invalid number format"

	case errors.Is(err, service.ErrUserNotFound):
		status = http.StatusNotFound
		code = "USER_NOT_FOUND"
		message = err.Error()

	case errors.Is(err, service.ErrInvalidAmount):
		status = http.StatusBadRequest
		code = "INVALID_AMOUNT"
		message = err.Error()

	case errors.Is(err, middleware.ErrUnauthorized):
		status = http.StatusUnauthorized
		code = "UNAUTHORIZED"
		message = "unauthorized"

	default:
		status = http.StatusInternalServerError
		code = "INTERNAL_ERROR"
		message = err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(dto.ErrorResponse{
		Error: dto.ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}
