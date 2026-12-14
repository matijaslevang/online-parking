package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"bank/internal/api"
	"bank/internal/auth"
	"bank/internal/config"
	"bank/internal/database"
	"bank/internal/exchange"
	"bank/internal/pspnotify"
)

func main() {
	// Prints the development cards with their security codes: docker compose exec bank service test-cards
	if len(os.Args) > 1 && os.Args[1] == "test-cards" {
		database.PrintTestCards(os.Stdout, os.Getenv("CARD_DATA_KEY"))
		return
	}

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

	if err := database.SeedCards(db, cfg.CardDataKey); err != nil {
		log.Fatalf("seed cards: %v", err)
	}

	notifier := pspnotify.Notifier{DB: db, PSPURL: cfg.PSPURL, Secret: cfg.PSPSecret}
	go notifier.Run(context.Background())

	issuerURLs := []string{cfg.KeycloakIssuerURL}
	if cfg.KeycloakMobileIssuerURL != "" {
		issuerURLs = append(issuerURLs, cfg.KeycloakMobileIssuerURL)
	}
	authenticator := auth.NewAuthenticator(issuerURLs, cfg.KeycloakJWKSURL, cfg.KeycloakAudience)
	rates := exchange.NewRates(cfg.ExchangeRateURL)
	router := api.NewRouter(db, authenticator, cfg.PSPSecret, cfg.PublicURL, rates, cfg.CardDataKey)

	log.Printf("bank service listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
