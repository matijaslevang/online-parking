package api

import (
	"net/http"

	"gorm.io/gorm"

	"bank/internal/auth"
)

func NewRouter(db *gorm.DB, authenticator *auth.Authenticator, pspSecret string, publicURL string) http.Handler {
	mux := http.NewServeMux()

	healthHandler := HealthHandler{DB: db}
	mux.HandleFunc("GET /api/health", healthHandler.Check)

	currentUserHandler := auth.RequireAnyRole(http.HandlerFunc(GetCurrentUser), "customer")
	mux.Handle("GET /api/me", authenticator.RequireUser(currentUserHandler))

	paymentHandler := PaymentHandler{DB: db, PSPSecret: pspSecret, PublicURL: publicURL}
	mux.HandleFunc("POST /api/payments", paymentHandler.Create)
	mux.HandleFunc("POST /api/payments/status", paymentHandler.Status)

	return mux
}
