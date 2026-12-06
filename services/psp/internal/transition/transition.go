package transition

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"psp/internal/models"
)

var (
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrConcurrentUpdate  = errors.New("transaction was changed by another request")
)

// Apply moves a transaction to a new status and writes the history row in the same database transaction.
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

		history := models.TransactionStatusHistory{
			TransactionID: current.ID,
			OldStatus:     current.Status,
			NewStatus:     newStatus,
			Source:        source,
			ChangedAt:     time.Now().UTC(),
		}
		return tx.Create(&history).Error
	})
}
