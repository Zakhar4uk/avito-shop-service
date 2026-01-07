package api

import (
	"balance-service/internal/dto"
	"balance-service/internal/service"
	"encoding/json"
	"net/http"
)

type AuthHandler struct {
	authService *service.AuthService
	jwtSecret   string
}

func NewAuthHandler(authService *service.AuthService, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		jwtSecret:   jwtSecret,
	}
}

func (h *AuthHandler) Auth(w http.ResponseWriter, r *http.Request) {
	var req dto.AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, err)
		return
	}

	user, err := h.authService.Authenticate(req.Username, req.Password)
	if err != nil {
		WriteError(w, err)
		return
	}

	token, err := service.GenerateToken(user.ID, h.jwtSecret)
	if err != nil {
		WriteError(w, err)
		return
	}

	json.NewEncoder(w).Encode(dto.AuthResponse{
		Token: token,
	})
}
