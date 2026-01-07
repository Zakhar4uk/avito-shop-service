package main

import (
	"balance-service/internal/api"
	"balance-service/internal/middleware"
	"balance-service/internal/repository"
	"balance-service/internal/service"
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"

	"github.com/go-chi/chi/v5"
)

func main() {
	dsn := "postgres://balance:balance@localhost:5432/balance?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("DB CONNECTED")

	jwtSecret := "super-secret-key"

	// =====================
	// REPOSITORIES
	// =====================
	userRepo := repository.NewPostgresUserRepository(db)
	balanceRepo := repository.NewPostgresBalanceRepository(db)

	// =====================
	// SERVICES
	// =====================
	authService := service.NewAuthService(userRepo)
	balanceService := service.NewBalanceService(balanceRepo)

	// =====================
	// HANDLERS
	// =====================
	authHandler := api.NewAuthHandler(authService, jwtSecret)
	balanceHandler := api.NewHandler(balanceService)

	// =====================
	// ROUTER
	// =====================
	r := chi.NewRouter()
	r.Use(middleware.Recovery)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	// PUBLIC
	r.Post("/api/auth", authHandler.Auth)

	// PROTECTED
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(jwtSecret))

		r.Get("/api/info", balanceHandler.Info)
	})

	log.Println("SERVER STARTED :8080")
	http.ListenAndServe(":8080", r)
}
