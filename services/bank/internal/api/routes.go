package api

import (
	"net/http"

	"gorm.io/gorm"

	"bank/internal/auth"
	"bank/internal/exchange"
)

func NewRouter(db *gorm.DB, authenticator *auth.Authenticator, pspSecret string, publicURL string, rates *exchange.Rates, cardDataKey string) http.Handler {
	mux := http.NewServeMux()

	healthHandler := HealthHandler{DB: db}
	mux.HandleFunc("GET /api/health", healthHandler.Check)

	currentUserHandler := auth.RequireAnyRole(http.HandlerFunc(GetCurrentUser), "customer")
	mux.Handle("GET /api/me", authenticator.RequireUser(currentUserHandler))

	paymentHandler := PaymentHandler{DB: db, PSPSecret: pspSecret, PublicURL: publicURL, Rates: rates}
	mux.HandleFunc("POST /api/payments", paymentHandler.Create)
	mux.HandleFunc("POST /api/payments/status", paymentHandler.Status)

	paymentPageHandler := PaymentPageHandler{DB: db}
	mux.HandleFunc("GET /api/payments/{paymentId}", paymentPageHandler.Get)

	cardPaymentHandler := CardPaymentHandler{DB: db, CardDataKey: cardDataKey, Rates: rates}
	mux.HandleFunc("POST /api/payments/{paymentId}/card", cardPaymentHandler.Pay)

	qrPaymentHandler := QRPaymentHandler{DB: db}
	validateQRHandler := auth.RequireAnyRole(http.HandlerFunc(qrPaymentHandler.Validate), "customer")
	mux.Handle("POST /api/qr/validate", authenticator.RequireUser(validateQRHandler))
	payQRHandler := auth.RequireAnyRole(http.HandlerFunc(qrPaymentHandler.Pay), "customer")
	mux.Handle("POST /api/qr/pay", authenticator.RequireUser(payQRHandler))

	return mux
}
