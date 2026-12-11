package main

import (
	"context"
	"log"
	"net/http"

	"psp/internal/api"
	"psp/internal/auth"
	"psp/internal/callback"
	"psp/internal/config"
	"psp/internal/database"
	"psp/internal/keycloak"
	"psp/internal/plugin"
	"psp/internal/plugin/bank"
	"psp/internal/plugin/paypal"
	"psp/internal/poller"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	registry := plugin.NewRegistry()
	if cfg.PayPalClientID != "" && cfg.PayPalClientSecret != "" {
		if err := registry.Register(paypal.New(cfg.PayPalClientID, cfg.PayPalClientSecret, cfg.PayPalBaseURL)); err != nil {
			log.Fatalf("register paypal plugin: %v", err)
		}
	} else {
		log.Printf("PAYPAL_CLIENT_ID or PAYPAL_CLIENT_SECRET is empty, PayPal method is disabled")
	}

	if cfg.BankSecret != "" {
		if err := registry.Register(bank.New("CARD", "Card", cfg.BankURL, cfg.BankSecret)); err != nil {
			log.Fatalf("register card plugin: %v", err)
		}
		if err := registry.Register(bank.New("QR", "QR code (IPS)", cfg.BankURL, cfg.BankSecret)); err != nil {
			log.Fatalf("register QR plugin: %v", err)
		}
	} else {
		log.Printf("BANK_HMAC_SECRET is empty, CARD and QR methods are disabled")
	}

	if err := database.SyncPaymentMethods(db, registry); err != nil {
		log.Fatalf("sync payment methods: %v", err)
	}

	statusPoller := poller.Poller{DB: db, Registry: registry}
	go statusPoller.Run(context.Background())

	callbackDispatcher := callback.Dispatcher{DB: db, EncryptionKey: cfg.CallbackEncryptionKey}
	go callbackDispatcher.Run(context.Background())

	authenticator := auth.NewAuthenticator(cfg.KeycloakIssuerURL, cfg.KeycloakJWKSURL, cfg.KeycloakAudience)
	keycloakAdmin := keycloak.NewAdminClient(cfg.KeycloakURL, cfg.KeycloakRealm, cfg.KeycloakClientID, cfg.KeycloakClientSecret)
	router := api.NewRouter(db, authenticator, keycloakAdmin, registry, cfg.PublicURL, cfg.CallbackEncryptionKey, cfg.BankSecret)

	log.Printf("psp service listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
