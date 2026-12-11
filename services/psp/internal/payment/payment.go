package payment

import (
	"errors"
	"log"
	"time"

	"gorm.io/gorm"

	"psp/internal/models"
	"psp/internal/plugin"
	"psp/internal/transition"
)

// FinishAttempt only changes an attempt that is still pending, so a parallel request cannot overwrite the result.
// It returns true when this call finished the attempt.
func FinishAttempt(db *gorm.DB, attemptID string, status string, externalReference string, reason string) bool {
	updates := map[string]any{
		"status":         status,
		"failure_reason": reason,
		"finished_at":    time.Now().UTC(),
	}
	if externalReference != "" {
		updates["external_reference"] = externalReference
	}

	result := db.Model(&models.PaymentAttempt{}).
		Where("id = ? AND status = ?", attemptID, plugin.AttemptPending).
		Updates(updates)
	if result.Error != nil {
		log.Printf("finish attempt %s: %v", attemptID, result.Error)
		return false
	}
	return result.RowsAffected == 1
}

// MoveTransaction ignores a lost race: another request already changed the transaction.
// It returns true when the transaction was moved.
func MoveTransaction(db *gorm.DB, transactionID string, newStatus string, source string) bool {
	err := transition.Apply(db, transactionID, newStatus, source)
	if errors.Is(err, transition.ErrConcurrentUpdate) || errors.Is(err, transition.ErrInvalidTransition) {
		log.Printf("transaction %s was not moved to %s: %v", transactionID, newStatus, err)
		return false
	}
	if err != nil {
		log.Printf("move transaction %s to %s: %v", transactionID, newStatus, err)
		return false
	}
	return true
}
