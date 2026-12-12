package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/audit"
	"psp/internal/models"
	"psp/internal/plugin"
	"psp/internal/refund"
	"psp/internal/transition"
)

const (
	refundSource  = "merchant-refund"
	refundReason  = "refund requested by merchant"
	refundTimeout = 30 * time.Second
)

var errNotRefundable = errors.New("transaction is not refundable")

type RefundHandler struct {
	DB        *gorm.DB
	Registry  *plugin.Registry
	PublicURL string
}

// Refund returns the whole payment. Only a SUCCESS transaction can be refunded.
// Repeating the request for a transaction that is already being refunded or refunded returns its current status.
// The answer is 200 when the refund is done and 202 when the provider has not confirmed it yet.
func (h RefundHandler) Refund(w http.ResponseWriter, r *http.Request) {
	client := merchantFromContext(r.Context())

	transactionID := r.PathValue("id")
	if !transactionIDPattern.MatchString(transactionID) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}

	refundID, err := h.startRefund(client.ID, transactionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	if errors.Is(err, errNotRefundable) {
		writeError(w, http.StatusConflict, "only a transaction in SUCCESS status can be refunded")
		return
	}
	if err != nil {
		log.Printf("start refund of transaction %s: %v", transactionID, err)
		writeError(w, http.StatusInternalServerError, "could not start refund")
		return
	}

	if refundID != "" {
		audit.Log(h.DB, models.AuditEvent{
			EventType:  audit.EventRefundRequested,
			ActorType:  audit.ActorMerchant,
			ActorID:    client.MerchantID,
			EntityType: audit.EntityTransaction,
			EntityID:   transactionID,
			Origin:     audit.Origin(r),
			Details:    "refund " + refundID,
		})
		h.process(r.Context(), refundID)
	}

	var transaction models.PspTransaction
	if err := h.DB.First(&transaction, "id = ?", transactionID).Error; err != nil {
		log.Printf("load transaction %s: %v", transactionID, err)
		writeError(w, http.StatusInternalServerError, "could not load transaction")
		return
	}

	statusCode := http.StatusAccepted
	if transaction.Status == models.TransactionRefunded {
		statusCode = http.StatusOK
	}
	writeJSON(w, statusCode, TransactionHandler{PublicURL: h.PublicURL}.toResponse(transaction))
}

// startRefund moves SUCCESS -> REFUND_PENDING and creates the refund record in one database transaction.
// The row lock makes parallel requests wait, so only one of them creates the refund.
// It returns an empty id when a refund already exists.
func (h RefundHandler) startRefund(clientID uint, transactionID string) (string, error) {
	var refundID string
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var transaction models.PspTransaction
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND client_id = ?", transactionID, clientID).First(&transaction).Error
		if err != nil {
			return err
		}
		if transaction.Status == models.TransactionRefundPending || transaction.Status == models.TransactionRefunded {
			return nil
		}
		if transaction.Status != models.TransactionSuccess {
			return errNotRefundable
		}

		var attempt models.PaymentAttempt
		err = tx.Where("transaction_id = ? AND status = ?", transaction.ID, plugin.AttemptSuccess).First(&attempt).Error
		if err != nil {
			return err
		}
		var method models.PaymentMethod
		if err := tx.First(&method, attempt.PaymentMethodID).Error; err != nil {
			return err
		}
		paymentPlugin, err := h.Registry.Get(method.Code)
		if err != nil {
			return err
		}

		if err := transition.Apply(tx, transaction.ID, models.TransactionRefundPending, refundSource); err != nil {
			return err
		}
		record := models.RefundRecord{
			TransactionID: transaction.ID,
			AttemptID:     attempt.ID,
			Type:          paymentPlugin.RefundType(),
			Status:        plugin.RefundPending,
			Amount:        transaction.Amount,
			Currency:      transaction.Currency,
			Reason:        refundReason,
		}
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		refundID = record.ID
		return nil
	})
	return refundID, err
}

// process runs even if the client disconnects. If the provider result is unknown, the refund stays pending
// and the poller repeats it.
func (h RefundHandler) process(ctx context.Context, refundID string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), refundTimeout)
	defer cancel()

	processor := refund.Processor{DB: h.DB, Registry: h.Registry}
	if err := processor.Process(ctx, refundID); err != nil {
		log.Printf("process refund %s: %v", refundID, err)
	}
}
