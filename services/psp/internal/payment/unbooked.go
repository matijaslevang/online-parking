package payment

import (
	"log"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/audit"
	"psp/internal/models"
	"psp/internal/plugin"
)

const (
	unbookedRefundReason    = "payment could not be booked, returned automatically"
	wrongChargeRefundReason = "provider charged a different amount, returned automatically"
	refundCreatorSource     = "payment-booking"
)

// RefundIfUnbooked is called after a provider confirmed a payment (captureID) of an attempt.
// If the PSP could not book it as the successful payment of its transaction (the attempt or the transaction
// was already finished by someone else), the customer was charged for nothing, so a refund is created.
// The refund processor sends it, and the poller repeats it if the provider answer is unknown.
// Use the same db handle that finished the attempt, so its own uncommitted changes are visible.
func RefundIfUnbooked(db *gorm.DB, attemptID string, captureID string, refundType string) {
	var attempt models.PaymentAttempt
	var transaction models.PspTransaction
	err := db.First(&attempt, "id = ?", attemptID).Error
	if err == nil {
		err = db.First(&transaction, "id = ?", attempt.TransactionID).Error
	}
	if err != nil {
		log.Printf("check booking of attempt %s: %v", attemptID, err)
		return
	}

	// A transaction still PENDING is being booked by the request that finished the attempt.
	finalWithoutPayment := transaction.Status == models.TransactionFailed || transaction.Status == models.TransactionExpired
	booked := attempt.Status == plugin.AttemptSuccess && attempt.ExternalReference == captureID && !finalWithoutPayment
	if booked {
		return
	}

	createRefund(db, attempt, transaction.ID, captureID, refundType, transaction.Amount, transaction.Currency, unbookedRefundReason)
}

// RefundWrongCharge is called when the provider took money that is not the expected payment (a different
// amount or currency). The charged money is returned, and the transaction is not paid by it.
func RefundWrongCharge(db *gorm.DB, attemptID string, captureID string, refundType string, chargedAmount string, chargedCurrency string) {
	amount, err := decimal.NewFromString(chargedAmount)
	if err != nil || chargedCurrency == "" || captureID == "" {
		log.Printf("wrong charge of attempt %s cannot be refunded: amount %q currency %q capture %q", attemptID, chargedAmount, chargedCurrency, captureID)
		return
	}

	var attempt models.PaymentAttempt
	if err := db.First(&attempt, "id = ?", attemptID).Error; err != nil {
		log.Printf("load attempt %s: %v", attemptID, err)
		return
	}
	createRefund(db, attempt, attempt.TransactionID, captureID, refundType, amount, chargedCurrency, wrongChargeRefundReason)
}

func createRefund(db *gorm.DB, attempt models.PaymentAttempt, transactionID string, captureID string, refundType string, amount decimal.Decimal, currency string, reason string) {
	err := db.Model(&models.PaymentAttempt{}).
		Where("id = ? AND external_reference = ''", attempt.ID).
		Update("external_reference", captureID).Error
	if err != nil {
		log.Printf("save capture id of attempt %s: %v", attempt.ID, err)
		return
	}

	record := models.RefundRecord{
		TransactionID: transactionID,
		AttemptID:     attempt.ID,
		Type:          refundType,
		Status:        plugin.RefundPending,
		Unbooked:      true,
		Amount:        amount,
		Currency:      currency,
		Reason:        reason,
	}
	result := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
	if result.Error != nil {
		log.Printf("create refund for attempt %s: %v", attempt.ID, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		return
	}

	log.Printf("payment %s of attempt %s was not booked, refund %s created", captureID, attempt.ID, record.ID)
	audit.Log(db, models.AuditEvent{
		EventType:  audit.EventUnbookedRefundCreated,
		ActorType:  audit.ActorSystem,
		ActorID:    refundCreatorSource,
		EntityType: audit.EntityTransaction,
		EntityID:   transactionID,
		Details:    "refund " + record.ID + ": " + amount.StringFixed(2) + " " + currency,
	})
}
