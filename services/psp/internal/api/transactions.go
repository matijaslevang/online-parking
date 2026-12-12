package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/audit"
	"psp/internal/models"
)

const (
	defaultTransactionLifetime = 15 * time.Minute
	maxTransactionLifetime     = 60 * time.Minute
	maxMerchantOrderIDLength   = 100
)

var (
	currencyPattern      = regexp.MustCompile(`^[A-Z]{3}$`)
	transactionIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

type TransactionHandler struct {
	DB        *gorm.DB
	PublicURL string
}

type initTransactionRequest struct {
	MerchantOrderID   string `json:"merchantOrderId"`
	Amount            string `json:"amount"`
	Currency          string `json:"currency"`
	MerchantTimestamp string `json:"merchantTimestamp"`
	ExpiresAt         string `json:"expiresAt"`
}

type transactionResponse struct {
	PspTransactionID string    `json:"pspTransactionId"`
	MerchantOrderID  string    `json:"merchantOrderId"`
	Amount           string    `json:"amount"`
	Currency         string    `json:"currency"`
	Status           string    `json:"status"`
	RedirectURL      string    `json:"redirectUrl"`
	ExpiresAt        time.Time `json:"expiresAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

// Create initializes a transaction. Repeating the same merchantOrderId with the same amount and currency
// returns the existing transaction (double click protection). A different amount or currency returns 409.
func (h TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	client := merchantFromContext(r.Context())

	var request initTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	transaction, validationMessage := buildTransaction(client.ID, request, time.Now())
	if validationMessage != "" {
		writeError(w, http.StatusBadRequest, validationMessage)
		return
	}

	// The unique index on (client_id, merchant_order_id) decides the winner when two requests arrive together.
	result := h.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&transaction)
	if result.Error != nil {
		log.Printf("create transaction for client %d: %v", client.ID, result.Error)
		writeError(w, http.StatusInternalServerError, "could not create transaction")
		return
	}
	if result.RowsAffected == 1 {
		log.Printf("transaction %s created for client %d, order %s", transaction.ID, client.ID, transaction.MerchantOrderID)
		audit.Log(h.DB, models.AuditEvent{
			EventType:  audit.EventTransactionCreated,
			ActorType:  audit.ActorMerchant,
			ActorID:    client.MerchantID,
			EntityType: audit.EntityTransaction,
			EntityID:   transaction.ID,
			Origin:     audit.Origin(r),
			Details:    transaction.Amount.StringFixed(2) + " " + transaction.Currency,
		})
		writeJSON(w, http.StatusCreated, h.toResponse(transaction))
		return
	}

	var existing models.PspTransaction
	err := h.DB.Where("client_id = ? AND merchant_order_id = ?", client.ID, transaction.MerchantOrderID).First(&existing).Error
	if err != nil {
		log.Printf("load existing transaction for client %d: %v", client.ID, err)
		writeError(w, http.StatusInternalServerError, "could not load transaction")
		return
	}
	if !existing.Amount.Equal(transaction.Amount) || existing.Currency != transaction.Currency {
		writeError(w, http.StatusConflict, "ORDER_ID_CONFLICT: merchantOrderId already used with a different amount or currency")
		return
	}
	writeJSON(w, http.StatusOK, h.toResponse(existing))
}

// Get returns a transaction by its PSP id. A transaction of another client is reported as not found.
func (h TransactionHandler) Get(w http.ResponseWriter, r *http.Request) {
	client := merchantFromContext(r.Context())

	transactionID := r.PathValue("id")
	if !transactionIDPattern.MatchString(transactionID) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}

	var transaction models.PspTransaction
	err := h.DB.Where("id = ? AND client_id = ?", transactionID, client.ID).First(&transaction).Error
	h.respondWithTransaction(w, transaction, err)
}

// FindByMerchantOrderID returns a transaction by the merchantOrderId query parameter.
func (h TransactionHandler) FindByMerchantOrderID(w http.ResponseWriter, r *http.Request) {
	client := merchantFromContext(r.Context())

	merchantOrderID := r.URL.Query().Get("merchantOrderId")
	if merchantOrderID == "" {
		writeError(w, http.StatusBadRequest, "merchantOrderId is required")
		return
	}

	var transaction models.PspTransaction
	err := h.DB.Where("merchant_order_id = ? AND client_id = ?", merchantOrderID, client.ID).First(&transaction).Error
	h.respondWithTransaction(w, transaction, err)
}

func (h TransactionHandler) respondWithTransaction(w http.ResponseWriter, transaction models.PspTransaction, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if err != nil {
		log.Printf("load transaction: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load transaction")
		return
	}
	writeJSON(w, http.StatusOK, h.toResponse(transaction))
}

func (h TransactionHandler) toResponse(transaction models.PspTransaction) transactionResponse {
	return transactionResponse{
		PspTransactionID: transaction.ID,
		MerchantOrderID:  transaction.MerchantOrderID,
		Amount:           transaction.Amount.StringFixed(2),
		Currency:         transaction.Currency,
		Status:           transaction.Status,
		RedirectURL:      h.PublicURL + "/pay/" + transaction.ID,
		ExpiresAt:        transaction.ExpiresAt,
		UpdatedAt:        transaction.UpdatedAt,
	}
}

// buildTransaction validates the request. The second value is a validation message, empty if the request is valid.
func buildTransaction(clientID uint, request initTransactionRequest, now time.Time) (models.PspTransaction, string) {
	merchantOrderID := strings.TrimSpace(request.MerchantOrderID)
	if merchantOrderID == "" || len(merchantOrderID) > maxMerchantOrderIDLength {
		return models.PspTransaction{}, "merchantOrderId is required and must be at most 100 characters"
	}

	amount, err := decimal.NewFromString(request.Amount)
	if err != nil || !amount.IsPositive() || !amount.Round(2).Equal(amount) {
		return models.PspTransaction{}, "amount must be a positive decimal with at most 2 decimal places"
	}

	if !currencyPattern.MatchString(request.Currency) {
		return models.PspTransaction{}, "currency must be a 3-letter ISO 4217 code"
	}

	merchantTimestamp, err := time.Parse(time.RFC3339, request.MerchantTimestamp)
	if err != nil {
		return models.PspTransaction{}, "merchantTimestamp must be an RFC 3339 timestamp"
	}

	expiresAt := now.Add(defaultTransactionLifetime)
	if request.ExpiresAt != "" {
		requestedExpiry, err := time.Parse(time.RFC3339, request.ExpiresAt)
		if err != nil || !requestedExpiry.After(now) {
			return models.PspTransaction{}, "expiresAt must be a future RFC 3339 timestamp"
		}
		expiresAt = requestedExpiry
	}
	latestExpiry := now.Add(maxTransactionLifetime)
	if expiresAt.After(latestExpiry) {
		expiresAt = latestExpiry
	}

	return models.PspTransaction{
		ClientID:          clientID,
		MerchantOrderID:   merchantOrderID,
		Amount:            amount,
		Currency:          request.Currency,
		MerchantTimestamp: merchantTimestamp,
		Status:            models.TransactionCreated,
		ExpiresAt:         expiresAt.UTC(),
	}, ""
}
