package handler

import (
	"balance-service/internal/api/middleware"
	"log"
	"net/http"
)

func GetBalance(w http.ResponseWriter, r *http.Request) {
	requestID := middleware.GetRequestID(r.Context())
	log.Println("request id:", requestID)
}
