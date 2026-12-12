package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"psp/internal/audit"
	"psp/internal/models"
	"psp/internal/payment"
	"psp/internal/plugin"
	"psp/internal/plugin/bank"
)

const bankNotificationSource = "bank-notification"

// BankNotificationHandler receives the final payment status from the acquirer bank (spec step 6).
// The endpoint is public, so every notification must carry a valid bank signature.
type BankNotificationHandler struct {
	DB     *gorm.DB
	Secret string
}

// Receive applies the notification to the attempt. A repeated notification changes nothing and still
// returns 204, so the bank stops sending it.
func (h BankNotificationHandler) Receive(w http.ResponseWriter, r *http.Request) {
	if h.Secret == "" {
		writeError(w, http.StatusServiceUnavailable, "bank payments are not configured")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	err = bank.VerifySignature(h.Secret, r.Header.Get("X-Bank-Timestamp"), body, r.Header.Get("X-Bank-Signature"), time.Now())
	if err != nil {
		log.Printf("bank notification rejected: invalid signature from %s", r.RemoteAddr)
		audit.Log(h.DB, models.AuditEvent{
			EventType:  audit.EventBankNotificationRejected,
			ActorType:  audit.ActorUnknown,
			ActorID:    "bank-notification",
			EntityType: audit.EntityAttempt,
			EntityID:   "-",
			Outcome:    audit.OutcomeFailure,
			Origin:     audit.Origin(r),
			Details:    "invalid signature",
		})
		writeError(w, http.StatusUnauthorized, "invalid signature")
		return
	}

	var message bank.StatusMessage
	if err := json.Unmarshal(body, &message); err != nil || message.PaymentID == "" {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var attempt models.PaymentAttempt
	err = h.DB.Where("external_id = ? AND stan = ?", message.PaymentID, message.STAN).First(&attempt).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("bank notification for unknown payment %s", message.PaymentID)
		writeError(w, http.StatusNotFound, "payment not found")
		return
	}
	var transaction models.PspTransaction
	if err == nil {
		err = h.DB.First(&transaction, "id = ?", attempt.TransactionID).Error
	}
	if err != nil {
		log.Printf("load attempt for bank payment %s: %v", message.PaymentID, err)
		writeError(w, http.StatusInternalServerError, "could not apply notification")
		return
	}

	if attempt.Status != plugin.AttemptPending {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	result := bank.ToStatusResult(message, transaction.Amount.StringFixed(2), transaction.Currency)
	switch result.Status {
	case plugin.AttemptSuccess:
		payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptSuccess, result.ExternalReference, "")
		payment.MoveTransaction(h.DB, transaction.ID, models.TransactionSuccess, bankNotificationSource)
	case plugin.AttemptFailed:
		payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptFailed, result.ExternalReference, result.FailureReason)
		payment.MoveTransaction(h.DB, transaction.ID, models.TransactionFailed, bankNotificationSource)
	case plugin.AttemptExpired:
		payment.FinishAttempt(h.DB, attempt.ID, plugin.AttemptExpired, "", result.FailureReason)
		payment.MoveTransaction(h.DB, transaction.ID, models.TransactionExpired, bankNotificationSource)
	default:
		writeError(w, http.StatusBadRequest, "notification status is not final")
		return
	}
	log.Printf("bank notification: attempt %s is %s", attempt.ID, result.Status)
	audit.Log(h.DB, models.AuditEvent{
		EventType:  audit.EventBankNotificationReceived,
		ActorType:  audit.ActorBank,
		ActorID:    "bank",
		EntityType: audit.EntityAttempt,
		EntityID:   attempt.ID,
		Origin:     audit.Origin(r),
		Details:    result.Status,
	})
	w.WriteHeader(http.StatusNoContent)
}
