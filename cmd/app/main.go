package main

import (
	authHandler "balance-service/internal/api/auth"
	balanceHandler "balance-service/internal/api/balance"
	"balance-service/internal/api/middleware"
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
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("✅ DB CONNECTED")

	jwtSecret := "super-secret-key-change-in-production"

	// =====================
	// REPOSITORIES
	// =====================
	userRepo := repository.NewPostgresUserRepository(db)
	merchRepo := repository.NewPostgresMerchRepository(db)
	txManager := repository.NewTxManager(db)

	// =====================
	// SERVICES
	// =====================
	authService := service.NewAuthService(userRepo)
	balanceService := service.NewBalanceService(userRepo, merchRepo, txManager)

	// =====================
	// HANDLERS
	// =====================
	authHandler := authHandler.NewHandler(authService, jwtSecret)
	balanceHandler := balanceHandler.NewHandler(balanceService)

	// =====================
	// ROUTER
	// =====================
	r := chi.NewRouter()
	r.Use(middleware.Recovery)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	// PUBLIC ROUTES
	r.Post("/api/auth", authHandler.Auth)

	// HEALTH CHECK
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// PROTECTED ROUTES
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(jwtSecret))

		r.Get("/api/info", balanceHandler.Info)
		r.Post("/api/add-coins", balanceHandler.AddCoins)
		r.Post("/api/send-coin", balanceHandler.SendCoin)
		r.Post("/api/subtract-coins", balanceHandler.SubtractCoins)
		r.Post("/api/buy/{item}", balanceHandler.Buy)
	})

	log.Println("🚀 SERVER STARTED ON :8080")

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal("Server error:", err)
	}
}
