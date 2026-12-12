package config

import (
	"encoding/hex"
	"errors"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port              string
	DatabaseURL       string
	KeycloakIssuerURL string
	KeycloakJWKSURL   string
	KeycloakAudience  string

	// Used to create merchant users through the Keycloak Admin API.
	KeycloakURL          string
	KeycloakRealm        string
	KeycloakClientID     string
	KeycloakClientSecret string

	// Public address of the PSP, used to build the redirect URL returned to clients.
	PublicURL string

	// PayPal sandbox credentials. If they are empty, the PayPal method is not registered.
	PayPalClientID     string
	PayPalClientSecret string
	PayPalBaseURL      string

	// Acquirer bank API. If the secret is empty, the CARD and QR methods are not registered.
	BankURL    string
	BankSecret string

	// 32-byte AES key (64 hex characters) that protects the callback secrets of clients.
	CallbackEncryptionKey []byte

	// Open database connections per PSP instance. All instances together must stay below max_connections of Postgres.
	DBMaxOpenConnections int
}

func Load() (Config, error) {
	cfg := Config{
		Port:              getEnv("PORT", "8080"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		KeycloakIssuerURL: os.Getenv("KEYCLOAK_ISSUER_URL"),
		KeycloakJWKSURL:   os.Getenv("KEYCLOAK_JWKS_URL"),
		KeycloakAudience:  os.Getenv("KEYCLOAK_AUDIENCE"),

		KeycloakURL:          os.Getenv("KEYCLOAK_URL"),
		KeycloakRealm:        os.Getenv("KEYCLOAK_REALM"),
		KeycloakClientID:     os.Getenv("KEYCLOAK_CLIENT_ID"),
		KeycloakClientSecret: os.Getenv("KEYCLOAK_CLIENT_SECRET"),

		PublicURL: strings.TrimRight(os.Getenv("PSP_PUBLIC_URL"), "/"),

		PayPalClientID:     os.Getenv("PAYPAL_CLIENT_ID"),
		PayPalClientSecret: os.Getenv("PAYPAL_CLIENT_SECRET"),
		PayPalBaseURL:      getEnv("PAYPAL_BASE_URL", "https://api-m.sandbox.paypal.com"),

		BankURL:    getEnv("BANK_URL", "http://bank:8080"),
		BankSecret: os.Getenv("BANK_HMAC_SECRET"),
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
	if cfg.KeycloakURL == "" {
		return Config{}, errors.New("KEYCLOAK_URL is required")
	}
	if cfg.KeycloakRealm == "" {
		return Config{}, errors.New("KEYCLOAK_REALM is required")
	}
	if cfg.KeycloakClientID == "" {
		return Config{}, errors.New("KEYCLOAK_CLIENT_ID is required")
	}
	if cfg.KeycloakClientSecret == "" {
		return Config{}, errors.New("KEYCLOAK_CLIENT_SECRET is required")
	}
	if cfg.PublicURL == "" {
		return Config{}, errors.New("PSP_PUBLIC_URL is required")
	}

	key, err := hex.DecodeString(os.Getenv("CALLBACK_ENCRYPTION_KEY"))
	if err != nil || len(key) != 32 {
		return Config{}, errors.New("CALLBACK_ENCRYPTION_KEY is required and must be 64 hex characters")
	}
	cfg.CallbackEncryptionKey = key

	cfg.DBMaxOpenConnections, err = strconv.Atoi(getEnv("DB_MAX_OPEN_CONNS", "25"))
	if err != nil || cfg.DBMaxOpenConnections < 2 {
		return Config{}, errors.New("DB_MAX_OPEN_CONNS must be a number of at least 2")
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
