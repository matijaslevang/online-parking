package payment

import (
	"log"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/models"
	"psp/internal/plugin"
)

const unbookedRefundReason = "payment could not be booked, returned automatically"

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

	err = db.Model(&models.PaymentAttempt{}).
		Where("id = ? AND external_reference = ''", attempt.ID).
		Update("external_reference", captureID).Error
	if err != nil {
		log.Printf("save capture id of attempt %s: %v", attempt.ID, err)
		return
	}

	record := models.RefundRecord{
		TransactionID: transaction.ID,
		AttemptID:     attempt.ID,
		Type:          refundType,
		Status:        plugin.RefundPending,
		Unbooked:      true,
		Amount:        transaction.Amount,
		Currency:      transaction.Currency,
		Reason:        unbookedRefundReason,
	}
	result := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
	if result.Error != nil {
		log.Printf("create refund for unbooked payment of attempt %s: %v", attempt.ID, result.Error)
		return
	}
	if result.RowsAffected == 1 {
		log.Printf("payment %s of attempt %s was not booked, refund %s created", captureID, attempt.ID, record.ID)
	}
}
