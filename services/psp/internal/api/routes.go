package api

import (
	"net/http"

	"gorm.io/gorm"

	"psp/internal/auth"
	"psp/internal/keycloak"
	"psp/internal/plugin"
)

func NewRouter(db *gorm.DB, authenticator *auth.Authenticator, keycloakAdmin *keycloak.AdminClient, registry *plugin.Registry, publicURL string, encryptionKey []byte, bankSecret string) http.Handler {
	mux := http.NewServeMux()

	healthHandler := HealthHandler{DB: db}
	mux.HandleFunc("GET /api/health", healthHandler.Check)

	currentUserHandler := auth.RequireAnyRole(http.HandlerFunc(GetCurrentUser), "super-admin", "merchant")
	mux.Handle("GET /api/me", authenticator.RequireUser(currentUserHandler))

	clientHandler := ClientHandler{DB: db, Keycloak: keycloakAdmin, EncryptionKey: encryptionKey}
	listClientsHandler := auth.RequireAnyRole(http.HandlerFunc(clientHandler.List), "super-admin")
	createClientHandler := auth.RequireAnyRole(http.HandlerFunc(clientHandler.Create), "super-admin")
	setClientActiveHandler := auth.RequireAnyRole(http.HandlerFunc(clientHandler.SetActive), "super-admin")
	mux.Handle("GET /api/clients", authenticator.RequireUser(listClientsHandler))
	mux.Handle("POST /api/clients", authenticator.RequireUser(createClientHandler))
	mux.Handle("PATCH /api/clients/{id}/active", authenticator.RequireUser(setClientActiveHandler))

	paymentPluginHandler := PaymentPluginHandler{Registry: registry}
	listPluginsHandler := auth.RequireAnyRole(http.HandlerFunc(paymentPluginHandler.List), "super-admin")
	mux.Handle("GET /api/payment-plugins", authenticator.RequireUser(listPluginsHandler))

	auditEventHandler := AuditEventHandler{DB: db}
	listAuditEventsHandler := auth.RequireAnyRole(http.HandlerFunc(auditEventHandler.List), "super-admin")
	mux.Handle("GET /api/audit-events", authenticator.RequireUser(listAuditEventsHandler))

	paymentMethodHandler := PaymentMethodHandler{DB: db}
	listMethodsHandler := auth.RequireAnyRole(http.HandlerFunc(paymentMethodHandler.List), "merchant")
	setMethodActiveHandler := auth.RequireAnyRole(http.HandlerFunc(paymentMethodHandler.SetActive), "merchant")
	mux.Handle("GET /api/my/payment-methods", authenticator.RequireUser(listMethodsHandler))
	mux.Handle("PATCH /api/my/payment-methods/{id}/active", authenticator.RequireUser(setMethodActiveHandler))

	portalHandler := ClientPortalHandler{DB: db, EncryptionKey: encryptionKey}
	getPortalHandler := auth.RequireAnyRole(http.HandlerFunc(portalHandler.Get), "merchant")
	updateSettingsHandler := auth.RequireAnyRole(http.HandlerFunc(portalHandler.UpdateSettings), "merchant")
	regenerateKeyHandler := auth.RequireAnyRole(http.HandlerFunc(portalHandler.RegenerateApiKey), "merchant")
	regenerateSecretHandler := auth.RequireAnyRole(http.HandlerFunc(portalHandler.RegenerateCallbackSecret), "merchant")
	mux.Handle("GET /api/my/profile", authenticator.RequireUser(getPortalHandler))
	mux.Handle("PUT /api/my/settings", authenticator.RequireUser(updateSettingsHandler))
	mux.Handle("POST /api/my/api-key", authenticator.RequireUser(regenerateKeyHandler))
	mux.Handle("POST /api/my/callback-secret", authenticator.RequireUser(regenerateSecretHandler))

	myTransactionHandler := MyTransactionHandler{DB: db}
	listMyTransactionsHandler := auth.RequireAnyRole(http.HandlerFunc(myTransactionHandler.List), "merchant")
	myTransactionHistoryHandler := auth.RequireAnyRole(http.HandlerFunc(myTransactionHandler.History), "merchant")
	mux.Handle("GET /api/my/transactions", authenticator.RequireUser(listMyTransactionsHandler))
	mux.Handle("GET /api/my/transactions/{id}/history", authenticator.RequireUser(myTransactionHistoryHandler))

	transactionHandler := TransactionHandler{DB: db, PublicURL: publicURL}
	mux.Handle("POST /api/transactions", RequireMerchantApiKey(db, http.HandlerFunc(transactionHandler.Create)))
	mux.Handle("GET /api/transactions", RequireMerchantApiKey(db, http.HandlerFunc(transactionHandler.FindByMerchantOrderID)))
	mux.Handle("GET /api/transactions/{id}", RequireMerchantApiKey(db, http.HandlerFunc(transactionHandler.Get)))

	refundHandler := RefundHandler{DB: db, Registry: registry, PublicURL: publicURL}
	mux.Handle("POST /api/transactions/{id}/refund", RequireMerchantApiKey(db, http.HandlerFunc(refundHandler.Refund)))

	payHandler := PayHandler{DB: db}
	mux.HandleFunc("GET /api/pay/{id}", payHandler.Get)

	selectMethodHandler := SelectMethodHandler{DB: db, Registry: registry, PublicURL: publicURL}
	mux.HandleFunc("POST /api/pay/{id}/select-method", selectMethodHandler.SelectMethod)

	payReturnHandler := PayReturnHandler{DB: db, Registry: registry, PublicURL: publicURL}
	mux.HandleFunc("GET /api/pay/attempts/{id}/return", payReturnHandler.Return)
	mux.HandleFunc("GET /api/pay/attempts/{id}/cancel", payReturnHandler.Cancel)

	bankNotificationHandler := BankNotificationHandler{DB: db, Secret: bankSecret}
	mux.HandleFunc("POST /api/bank/notifications", bankNotificationHandler.Receive)

	return mux
}
