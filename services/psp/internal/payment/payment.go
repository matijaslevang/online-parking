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
func FinishAttempt(db *gorm.DB, attemptID string, status string, externalReference string, reason string) {
	updates := map[string]any{
		"status":         status,
		"failure_reason": reason,
		"finished_at":    time.Now().UTC(),
	}
	if externalReference != "" {
		updates["external_reference"] = externalReference
	}

	err := db.Model(&models.PaymentAttempt{}).
		Where("id = ? AND status = ?", attemptID, plugin.AttemptPending).
		Updates(updates).Error
	if err != nil {
		log.Printf("finish attempt %s: %v", attemptID, err)
	}
}

// MoveTransaction ignores a lost race: another request already changed the transaction.
func MoveTransaction(db *gorm.DB, transactionID string, newStatus string, source string) {
	err := transition.Apply(db, transactionID, newStatus, source)
	if errors.Is(err, transition.ErrConcurrentUpdate) || errors.Is(err, transition.ErrInvalidTransition) {
		log.Printf("transaction %s was not moved to %s: %v", transactionID, newStatus, err)
		return
	}
	if err != nil {
		log.Printf("move transaction %s to %s: %v", transactionID, newStatus, err)
	}
}
