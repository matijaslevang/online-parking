package transition

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/audit"
	"psp/internal/models"
)

var (
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrConcurrentUpdate  = errors.New("transaction was changed by another request")
)

// Statuses the client is told about with a callback.
var callbackStatuses = map[string]bool{
	models.TransactionSuccess:  true,
	models.TransactionFailed:   true,
	models.TransactionExpired:  true,
	models.TransactionRefunded: true,
}

// Apply moves a transaction to a new status and writes the history row and the audit row in the same database transaction.
// For statuses the client must be told about, the callback delivery row is written in that same transaction,
// so a callback is never lost when the PSP stops right after the change.
// The update only succeeds if status and version are still the ones that were read, so two parallel
// requests cannot both apply a change. The loser gets ErrConcurrentUpdate and decides what to do
// after reloading the transaction (for example, treat it as already done).
func Apply(db *gorm.DB, transactionID string, newStatus string, source string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var current models.PspTransaction
		if err := tx.First(&current, "id = ?", transactionID).Error; err != nil {
			return err
		}
		if !current.CanTransitionTo(newStatus) {
			return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, current.Status, newStatus)
		}

		result := tx.Model(&models.PspTransaction{}).
			Where("id = ? AND status = ? AND version = ?", current.ID, current.Status, current.Version).
			Updates(map[string]any{"status": newStatus, "version": current.Version + 1})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrConcurrentUpdate
		}

		now := time.Now().UTC()
		history := models.TransactionStatusHistory{
			TransactionID: current.ID,
			OldStatus:     current.Status,
			NewStatus:     newStatus,
			Source:        source,
			ChangedAt:     now,
		}
		if err := tx.Create(&history).Error; err != nil {
			return err
		}

		auditEvent := models.AuditEvent{
			EventType:  audit.EventTransactionStatusChanged,
			ActorType:  audit.ActorSystem,
			ActorID:    source,
			EntityType: audit.EntityTransaction,
			EntityID:   current.ID,
			Details:    current.Status + " -> " + newStatus,
		}
		if err := audit.Record(tx, auditEvent); err != nil {
			return err
		}

		if !callbackStatuses[newStatus] {
			return nil
		}
		delivery := models.CallbackDelivery{
			TransactionID: current.ID,
			Status:        newStatus,
			State:         models.DeliveryPending,
			NextAttemptAt: now,
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&delivery).Error
	})
}
