package api

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	"gorm.io/gorm"

	"psp/internal/models"
	"psp/internal/payment"
	"psp/internal/plugin"
)

const customerReturnSource = "customer-return"

// PayReturnHandler receives the customer when the payment provider sends them back to the PSP.
// The endpoints are public, the attempt id in the URL is the secret.
type PayReturnHandler struct {
	DB        *gorm.DB
	Registry  *plugin.Registry
	PublicURL string
}

// Return completes the payment after the customer approved it at the provider (PayPal capture),
// or reads the final status from the provider for methods without a completion step (bank card and QR).
// If the result is unknown (provider unreachable), the attempt stays PENDING for the status poller.
func (h PayReturnHandler) Return(w http.ResponseWriter, r *http.Request) {
	attempt, transaction, found := h.loadAttempt(w, r)
	if !found {
		return
	}

	if attempt.Status != plugin.AttemptPending {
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
	if err != nil {
		log.Printf("no plugin for method %s of attempt %s", method.Code, attempt.ID)
		writeError(w, http.StatusInternalServerError, "could not complete payment")
		return
	}

	finalizer, canFinalize := paymentPlugin.(plugin.Finalizer)
	if !canFinalize {
		h.applyProviderStatus(w, r, paymentPlugin, attempt, transaction)
		return
	}

	if r.URL.Query().Get("token") != attempt.ExternalID {
		writeError(w, http.StatusBadRequest, "invalid payment token")
		return
	}

	// A payment finished after the deadline would need a refund, so it is not even started.
	if time.Now().After(attempt.ExpiresAt) {
		payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptExpired, "", "deadline passed before the payment was completed")
		payment.MoveTransaction(h.DB, transaction.ID, models.TransactionExpired, "paypal-return")
		h.redirectCustomer(w, r, transaction.ID)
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
		booked := payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptSuccess, result.ExternalReference, "") &&
			payment.MoveTransaction(h.DB, transaction.ID, models.TransactionSuccess, "paypal-return")
		if !booked {
			payment.RefundIfUnbooked(h.DB, attempt.ID, result.ExternalReference, paymentPlugin.RefundType())
		}
	case plugin.AttemptFailed:
		log.Printf("attempt %s failed: %s", attempt.ID, result.FailureReason)
		payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptFailed, result.ExternalReference, result.FailureReason)
		payment.MoveTransaction(h.DB, transaction.ID, models.TransactionFailed, "paypal-return")
		if result.ChargedAmount != "" {
			payment.RefundWrongCharge(h.DB, attempt.ID, result.ExternalReference, paymentPlugin.RefundType(), result.ChargedAmount, result.ChargedCurrency)
		}
	default:
		log.Printf("attempt %s is not final yet, keeping it pending", attempt.ID)
	}
	h.redirectCustomer(w, r, transaction.ID)
}

// applyProviderStatus is used for methods where the provider completes the payment itself (bank card and QR).
// The customer's return proves nothing, so the PSP asks the provider for the status. If the status is not final
// yet (or the provider is unreachable), the attempt stays PENDING for the bank notification or the status poller.
func (h PayReturnHandler) applyProviderStatus(w http.ResponseWriter, r *http.Request, paymentPlugin plugin.PaymentPlugin, attempt models.PaymentAttempt, transaction models.PspTransaction) {
	var client models.Client
	if err := h.DB.First(&client, transaction.ClientID).Error; err != nil {
		log.Printf("load client %d: %v", transaction.ClientID, err)
		writeError(w, http.StatusInternalServerError, "could not complete payment")
		return
	}

	result, err := paymentPlugin.CheckStatus(r.Context(), plugin.StatusRequest{
		AttemptID:      attempt.ID,
		ExternalID:     attempt.ExternalID,
		Amount:         transaction.Amount.StringFixed(2),
		Currency:       transaction.Currency,
		BankMerchantID: client.BankMerchantID,
		STAN:           attempt.STAN,
		PSPTimestamp:   attempt.CreatedAt,
	})
	if err != nil {
		log.Printf("check status of attempt %s on return: %v", attempt.ID, err)
		h.redirectCustomer(w, r, transaction.ID)
		return
	}

	switch result.Status {
	case plugin.AttemptSuccess:
		payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptSuccess, result.ExternalReference, "")
		payment.MoveTransaction(h.DB, transaction.ID, models.TransactionSuccess, customerReturnSource)
	case plugin.AttemptFailed:
		payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptFailed, result.ExternalReference, result.FailureReason)
		payment.MoveTransaction(h.DB, transaction.ID, models.TransactionFailed, customerReturnSource)
	case plugin.AttemptExpired:
		payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptExpired, "", result.FailureReason)
		payment.MoveTransaction(h.DB, transaction.ID, models.TransactionExpired, customerReturnSource)
	default:
		log.Printf("attempt %s is not final yet on return, keeping it pending", attempt.ID)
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
		payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptCancelled, "", "cancelled by the customer")
		payment.MoveTransaction(h.DB, transaction.ID, models.TransactionFailed, "paypal-cancel")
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
