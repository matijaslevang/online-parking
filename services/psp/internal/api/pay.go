package api

import (
	"errors"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"psp/internal/models"
	"psp/internal/transition"
)

// PayHandler serves the public payment page. The customer has no login, so the transaction id is the secret token.
type PayHandler struct {
	DB *gorm.DB
}

type payMethod struct {
	Code        string `json:"code"`
	DisplayName string `json:"displayName"`
}

type payPageResponse struct {
	MerchantName string      `json:"merchantName"`
	Amount       string      `json:"amount"`
	Currency     string      `json:"currency"`
	Status       string      `json:"status"`
	ExpiresAt    time.Time   `json:"expiresAt"`
	Methods      []payMethod `json:"methods"`
}

// Get returns what the payment page needs. A CREATED transaction past its deadline is expired here,
// so the customer never sees a payable page for a dead transaction.
func (h PayHandler) Get(w http.ResponseWriter, r *http.Request) {
	transactionID := r.PathValue("id")
	if !transactionIDPattern.MatchString(transactionID) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}

	var transaction models.PspTransaction
	err := h.DB.First(&transaction, "id = ?", transactionID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if err != nil {
		log.Printf("load transaction %s: %v", transactionID, err)
		writeError(w, http.StatusInternalServerError, "could not load transaction")
		return
	}

	if transaction.Status == models.TransactionCreated && time.Now().After(transaction.ExpiresAt) {
		err := transition.Apply(h.DB, transaction.ID, models.TransactionExpired, "customer-page")
		if err != nil && !errors.Is(err, transition.ErrConcurrentUpdate) {
			log.Printf("expire transaction %s: %v", transaction.ID, err)
			writeError(w, http.StatusInternalServerError, "could not load transaction")
			return
		}
		if err := h.DB.First(&transaction, "id = ?", transactionID).Error; err != nil {
			log.Printf("reload transaction %s: %v", transaction.ID, err)
			writeError(w, http.StatusInternalServerError, "could not load transaction")
			return
		}
	}

	var client models.Client
	if err := h.DB.First(&client, transaction.ClientID).Error; err != nil {
		log.Printf("load client %d: %v", transaction.ClientID, err)
		writeError(w, http.StatusInternalServerError, "could not load transaction")
		return
	}

	methods := []payMethod{}
	err = h.DB.Table("client_payment_methods").
		Select("payment_methods.code, payment_methods.display_name").
		Joins("JOIN payment_methods ON payment_methods.id = client_payment_methods.payment_method_id").
		Where("client_payment_methods.client_id = ? AND client_payment_methods.active = ? AND payment_methods.active = ?",
			transaction.ClientID, true, true).
		Order("payment_methods.id").
		Scan(&methods).Error
	if err != nil {
		log.Printf("load methods for client %d: %v", transaction.ClientID, err)
		writeError(w, http.StatusInternalServerError, "could not load payment methods")
		return
	}

	writeJSON(w, http.StatusOK, payPageResponse{
		MerchantName: client.Name,
		Amount:       transaction.Amount.StringFixed(2),
		Currency:     transaction.Currency,
		Status:       transaction.Status,
		ExpiresAt:    transaction.ExpiresAt,
		Methods:      methods,
	})
}
