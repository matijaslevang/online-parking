package api

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	"gorm.io/gorm"

	"psp/internal/models"
	"psp/internal/plugin"
	"psp/internal/transition"
)

// PayReturnHandler receives the customer when the payment provider sends them back to the PSP.
// The endpoints are public, the attempt id in the URL is the secret.
type PayReturnHandler struct {
	DB        *gorm.DB
	Registry  *plugin.Registry
	PublicURL string
}

// Return completes the payment after the customer approved it at the provider.
// If the result is unknown (provider unreachable), the attempt stays PENDING for the status check.
func (h PayReturnHandler) Return(w http.ResponseWriter, r *http.Request) {
	attempt, transaction, found := h.loadAttempt(w, r)
	if !found {
		return
	}

	if attempt.Status != plugin.AttemptPending {
		h.redirectCustomer(w, r, transaction.ID)
		return
	}
	if r.URL.Query().Get("token") != attempt.ExternalID {
		writeError(w, http.StatusBadRequest, "invalid payment token")
		return
	}

	// A payment finished after the deadline would need a refund, so it is not even started.
	if time.Now().After(attempt.ExpiresAt) {
		h.finishAttempt(attempt.ID, plugin.AttemptExpired, "", "deadline passed before the payment was completed")
		h.moveTransaction(transaction.ID, models.TransactionExpired, "paypal-return")
		h.redirectCustomer(w, r, transaction.ID)
		return
	}

	var method models.PaymentMethod
	if err := h.DB.First(&method, attempt.PaymentMethodID).Error; err != nil {
		log.Printf("load payment method %d: %v", attempt.PaymentMethodID, err)
		writeError(w, http.StatusInternalServerError, "could not complete payment")
		return
	}
	paymentPlugin, err := h.Registry.Get(method.Code)
	finalizer, canFinalize := paymentPlugin.(plugin.Finalizer)
	if err != nil || !canFinalize {
		log.Printf("method %s cannot finalize attempt %s", method.Code, attempt.ID)
		writeError(w, http.StatusInternalServerError, "could not complete payment")
		return
	}

	result, err := finalizer.Finalize(r.Context(), plugin.FinalizeRequest{
		AttemptID:  attempt.ID,
		ExternalID: attempt.ExternalID,
		Amount:     transaction.Amount.StringFixed(2),
		Currency:   transaction.Currency,
	})
	if err != nil {
		log.Printf("finalize attempt %s: %v", attempt.ID, err)
		h.redirectCustomer(w, r, transaction.ID)
		return
	}

	switch result.Status {
	case plugin.AttemptSuccess:
		h.finishAttempt(attempt.ID, plugin.AttemptSuccess, result.ExternalReference, "")
		h.moveTransaction(transaction.ID, models.TransactionSuccess, "paypal-return")
	case plugin.AttemptFailed:
		log.Printf("attempt %s failed: %s", attempt.ID, result.FailureReason)
		h.finishAttempt(attempt.ID, plugin.AttemptFailed, result.ExternalReference, result.FailureReason)
		h.moveTransaction(transaction.ID, models.TransactionFailed, "paypal-return")
	default:
		log.Printf("attempt %s is not final yet, keeping it pending", attempt.ID)
	}
	h.redirectCustomer(w, r, transaction.ID)
}

// Cancel handles a customer who left the provider page without paying.
func (h PayReturnHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	attempt, transaction, found := h.loadAttempt(w, r)
	if !found {
		return
	}

	if attempt.Status == plugin.AttemptPending {
		h.finishAttempt(attempt.ID, plugin.AttemptCancelled, "", "cancelled by the customer")
		h.moveTransaction(transaction.ID, models.TransactionFailed, "paypal-cancel")
	}
	h.redirectCustomer(w, r, transaction.ID)
}

func (h PayReturnHandler) loadAttempt(w http.ResponseWriter, r *http.Request) (models.PaymentAttempt, models.PspTransaction, bool) {
	var attempt models.PaymentAttempt
	var transaction models.PspTransaction

	attemptID := r.PathValue("id")
	if !transactionIDPattern.MatchString(attemptID) {
		writeError(w, http.StatusNotFound, "payment not found")
		return attempt, transaction, false
	}

	err := h.DB.First(&attempt, "id = ?", attemptID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "payment not found")
		return attempt, transaction, false
	}
	if err == nil {
		err = h.DB.First(&transaction, "id = ?", attempt.TransactionID).Error
	}
	if err != nil {
		log.Printf("load attempt %s: %v", attemptID, err)
		writeError(w, http.StatusInternalServerError, "could not load payment")
		return attempt, transaction, false
	}
	return attempt, transaction, true
}

// finishAttempt only changes an attempt that is still pending, so a parallel request cannot overwrite the result.
func (h PayReturnHandler) finishAttempt(attemptID string, status string, externalReference string, reason string) {
	updates := map[string]any{
		"status":         status,
		"failure_reason": reason,
		"finished_at":    time.Now().UTC(),
	}
	if externalReference != "" {
		updates["external_reference"] = externalReference
	}

	err := h.DB.Model(&models.PaymentAttempt{}).
		Where("id = ? AND status = ?", attemptID, plugin.AttemptPending).
		Updates(updates).Error
	if err != nil {
		log.Printf("finish attempt %s: %v", attemptID, err)
	}
}

// moveTransaction ignores a lost race: another request already changed the transaction.
func (h PayReturnHandler) moveTransaction(transactionID string, newStatus string, source string) {
	err := transition.Apply(h.DB, transactionID, newStatus, source)
	if errors.Is(err, transition.ErrConcurrentUpdate) || errors.Is(err, transition.ErrInvalidTransition) {
		log.Printf("transaction %s was not moved to %s: %v", transactionID, newStatus, err)
		return
	}
	if err != nil {
		log.Printf("move transaction %s to %s: %v", transactionID, newStatus, err)
	}
}

// redirectCustomer sends the customer to the client's success, failed or error page.
// If the client has not set that URL, the PSP payment page shows the status instead.
func (h PayReturnHandler) redirectCustomer(w http.ResponseWriter, r *http.Request, transactionID string) {
	var transaction models.PspTransaction
	var client models.Client
	err := h.DB.First(&transaction, "id = ?", transactionID).Error
	if err == nil {
		err = h.DB.First(&client, transaction.ClientID).Error
	}
	if err != nil {
		log.Printf("load transaction %s for redirect: %v", transactionID, err)
		writeError(w, http.StatusInternalServerError, "could not load payment")
		return
	}

	var clientURL string
	switch transaction.Status {
	case models.TransactionSuccess:
		clientURL = client.SuccessURL
	case models.TransactionFailed, models.TransactionExpired:
		clientURL = client.FailedURL
	default:
		clientURL = client.ErrorURL
	}

	target := h.PublicURL + "/pay/" + transaction.ID
	if parsed, err := url.Parse(clientURL); err == nil && clientURL != "" {
		query := parsed.Query()
		query.Set("merchantOrderId", transaction.MerchantOrderID)
		parsed.RawQuery = query.Encode()
		target = parsed.String()
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}
