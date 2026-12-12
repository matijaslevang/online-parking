package api

import (
	"errors"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"psp/internal/models"
)

const myTransactionsLimit = 100

// MyTransactionHandler shows the logged-in client its own transactions in the portal.
type MyTransactionHandler struct {
	DB *gorm.DB
}

type myTransactionItem struct {
	ID              string    `json:"id"`
	MerchantOrderID string    `json:"merchantOrderId"`
	Amount          string    `json:"amount"`
	Currency        string    `json:"currency"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type myStatusChange struct {
	OldStatus string    `json:"oldStatus"`
	NewStatus string    `json:"newStatus"`
	Source    string    `json:"source"`
	ChangedAt time.Time `json:"changedAt"`
}

// List returns the newest transactions of the logged-in client.
func (h MyTransactionHandler) List(w http.ResponseWriter, r *http.Request) {
	client, found := loggedInClient(h.DB, w, r)
	if !found {
		return
	}

	var transactions []models.PspTransaction
	err := h.DB.Where("client_id = ?", client.ID).Order("created_at DESC").Limit(myTransactionsLimit).Find(&transactions).Error
	if err != nil {
		log.Printf("list transactions of client %d: %v", client.ID, err)
		writeError(w, http.StatusInternalServerError, "could not load transactions")
		return
	}

	items := make([]myTransactionItem, 0, len(transactions))
	for _, transaction := range transactions {
		items = append(items, myTransactionItem{
			ID:              transaction.ID,
			MerchantOrderID: transaction.MerchantOrderID,
			Amount:          transaction.Amount.StringFixed(2),
			Currency:        transaction.Currency,
			Status:          transaction.Status,
			CreatedAt:       transaction.CreatedAt,
			UpdatedAt:       transaction.UpdatedAt,
		})
	}
	writeJSON(w, http.StatusOK, items)
}

// History returns every status change of one transaction. A transaction of another client is reported as not found.
func (h MyTransactionHandler) History(w http.ResponseWriter, r *http.Request) {
	client, found := loggedInClient(h.DB, w, r)
	if !found {
		return
	}

	transactionID := r.PathValue("id")
	if !transactionIDPattern.MatchString(transactionID) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}

	var transaction models.PspTransaction
	err := h.DB.Where("id = ? AND client_id = ?", transactionID, client.ID).First(&transaction).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if err != nil {
		log.Printf("load transaction %s: %v", transactionID, err)
		writeError(w, http.StatusInternalServerError, "could not load transaction")
		return
	}

	var history []models.TransactionStatusHistory
	if err := h.DB.Where("transaction_id = ?", transaction.ID).Order("id").Find(&history).Error; err != nil {
		log.Printf("load history of transaction %s: %v", transaction.ID, err)
		writeError(w, http.StatusInternalServerError, "could not load history")
		return
	}

	changes := make([]myStatusChange, 0, len(history))
	for _, change := range history {
		changes = append(changes, myStatusChange{
			OldStatus: change.OldStatus,
			NewStatus: change.NewStatus,
			Source:    change.Source,
			ChangedAt: change.ChangedAt,
		})
	}
	writeJSON(w, http.StatusOK, changes)
}
