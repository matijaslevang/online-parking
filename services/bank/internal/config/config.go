package config

import (
	"errors"
	"os"
)

type Config struct {
	Port              string
	DatabaseURL       string
	KeycloakIssuerURL string
	// Optional. Keycloak address used by the mobile app on the local network.
	KeycloakMobileIssuerURL string
	KeycloakJWKSURL         string
	KeycloakAudience        string
	PublicURL               string
	PSPSecret               string
	PSPURL                  string
	ExchangeRateURL         string
	CardDataKey             string
}

func Load() (Config, error) {
	cfg := Config{
		Port:                    getEnv("PORT", "8080"),
		DatabaseURL:             os.Getenv("DATABASE_URL"),
		KeycloakIssuerURL:       os.Getenv("KEYCLOAK_ISSUER_URL"),
		KeycloakMobileIssuerURL: os.Getenv("KEYCLOAK_MOBILE_ISSUER_URL"),
		KeycloakJWKSURL:         os.Getenv("KEYCLOAK_JWKS_URL"),
		KeycloakAudience:        os.Getenv("KEYCLOAK_AUDIENCE"),
		PublicURL:               getEnv("BANK_PUBLIC_URL", "https://bank.localhost"),
		PSPSecret:               os.Getenv("PSP_HMAC_SECRET"),
		PSPURL:                  getEnv("PSP_URL", "http://psp:8080"),
		ExchangeRateURL:         getEnv("EXCHANGE_RATE_URL", "https://kurs.resenje.org"),
		CardDataKey:             os.Getenv("CARD_DATA_KEY"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.KeycloakIssuerURL == "" {
		return Config{}, errors.New("KEYCLOAK_ISSUER_URL is required")
	}
	if cfg.KeycloakJWKSURL == "" {
		return Config{}, errors.New("KEYCLOAK_JWKS_URL is required")
	}
	if cfg.KeycloakAudience == "" {
		return Config{}, errors.New("KEYCLOAK_AUDIENCE is required")
	}
	if cfg.PSPSecret == "" {
		return Config{}, errors.New("PSP_HMAC_SECRET is required")
	}
	if cfg.CardDataKey == "" {
		return Config{}, errors.New("CARD_DATA_KEY is required")
	}

	return cfg, nil
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
