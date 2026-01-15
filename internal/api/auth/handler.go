package auth

import (
	"balance-service/internal/api/httputil"
	"balance-service/internal/dto"
	"balance-service/internal/service"
	"encoding/json"
	"net/http"
)

type Handler struct {
	authService *service.AuthService
	jwtSecret   string
}

func NewHandler(authService *service.AuthService, jwtSecret string) *Handler {
	return &Handler{
		authService: authService,
		jwtSecret:   jwtSecret,
	}
}

func (h *Handler) Auth(w http.ResponseWriter, r *http.Request) {
	var req dto.AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, err)
		return
	}

	user, err := h.authService.Authenticate(req.Username, req.Password)
	if err != nil {
		httputil.WriteError(w, err)
		return
	}

	token, err := service.GenerateToken(user.ID, h.jwtSecret)
	if err != nil {
		httputil.WriteError(w, err)
		return
	}

	json.NewEncoder(w).Encode(dto.AuthResponse{
		Token: token,
	})
}
