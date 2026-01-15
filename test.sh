#!/bin/bash

echo "=== РЕСТРУКТУРИЗАЦИЯ ПРОЕКТА ==="

# 1. Создаем структуру папок
echo "1. Создаем структуру папок..."
mkdir -p internal/api/{auth,balance,middleware,httputil}

# 2. Копируем middleware
echo "2. Переносим middleware..."
cp internal/middleware/*.go internal/api/middleware/

# 3. Создаем новые файлы (шаблоны)
echo "3. Создаем новые файлы хендлеров..."

# Создаем auth/handler.go
cat > internal/api/auth/handler.go << 'EOF'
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
EOF

# ... продолжаем для других файлов ...

echo "4. Обновляем импорты..."
# Здесь нужно обновить импорты вручную

echo "=== ГОТОВО! ==="
echo "Теперь нужно:"
echo "1. Вручную обновить импорты во всех файлах"
echo "2. Проверить что все компилируется: go build ./..."
echo "3. Запустить тесты: go test ./..."