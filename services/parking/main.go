package main

import (
	"log"
	"net/http"

	"parking/internal/api"
	"parking/internal/auth"
	"parking/internal/config"
	"parking/internal/database"
	"parking/internal/psp"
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

	if err := database.Seed(db); err != nil {
		log.Fatalf("seed database: %v", err)
	}

	authenticator := auth.NewAuthenticator(cfg.KeycloakIssuerURL, cfg.KeycloakJWKSURL, cfg.KeycloakAudience)
	geocoder := api.NewNominatimGeocoder(cfg.NominatimURL)
	pspClient := psp.NewClient(cfg.PspURL, cfg.PspMerchantID, cfg.PspAPIKey)
	if cfg.PspMerchantID == "" || cfg.PspAPIKey == "" || cfg.PspCallbackSecret == "" {
		log.Printf("PSP_MERCHANT_ID, PSP_API_KEY or PSP_CALLBACK_SECRET is not set, payments will fail until they are")
	}
	router := api.NewRouter(db, authenticator, geocoder, pspClient, cfg.PspCallbackSecret)

	log.Printf("parking service listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
