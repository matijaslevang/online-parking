package refund

import (
	"context"
	"fmt"
	"log"

	"gorm.io/gorm"

	"psp/internal/audit"
	"psp/internal/models"
	"psp/internal/plugin"
	"psp/internal/transition"
)

const refundSource = "refund"

// Processor sends a pending refund to the payment provider and stores the result.
type Processor struct {
	DB       *gorm.DB
	Registry *plugin.Registry
}

// Process does nothing if the refund is not pending. When the provider confirms the refund, the refund record
// and the transaction (REFUND_PENDING -> REFUNDED, with the callback) are saved in one database transaction.
// A refund of an unbooked payment does not change the transaction.
// A returned error means the provider result is unknown, so the refund stays pending and is repeated later.
func (p Processor) Process(ctx context.Context, refundID string) error {
	var record models.RefundRecord
	if err := p.DB.First(&record, "id = ?", refundID).Error; err != nil {
		return err
	}
	if record.Status != plugin.RefundPending {
		return nil
	}

	var attempt models.PaymentAttempt
	if err := p.DB.First(&attempt, "id = ?", record.AttemptID).Error; err != nil {
		return err
	}
	var method models.PaymentMethod
	if err := p.DB.First(&method, attempt.PaymentMethodID).Error; err != nil {
		return err
	}
	paymentPlugin, err := p.Registry.Get(method.Code)
	if err != nil {
		return err
	}

	result, err := paymentPlugin.Refund(ctx, plugin.RefundRequest{
		RefundID:          record.ID,
		AttemptID:         attempt.ID,
		ExternalReference: attempt.ExternalReference,
		ProviderRefundID:  record.ExternalReference,
		Amount:            record.Amount.StringFixed(2),
		Currency:          record.Currency,
		Reason:            record.Reason,
	})
	if err != nil {
		return fmt.Errorf("refund %s: %w", record.ID, err)
	}
	return p.saveResult(record, result)
}

func (p Processor) saveResult(record models.RefundRecord, result plugin.RefundResult) error {
	reference := result.ExternalReference
	if reference == "" {
		reference = record.ExternalReference
	}

	switch result.Status {
	case plugin.RefundDone:
		return p.DB.Transaction(func(tx *gorm.DB) error {
			update := tx.Model(&models.RefundRecord{}).
				Where("id = ? AND status = ?", record.ID, plugin.RefundPending).
				Updates(map[string]any{"status": plugin.RefundDone, "external_reference": reference})
			if update.Error != nil {
				return update.Error
			}
			if update.RowsAffected == 0 {
				return nil
			}

			err := audit.Record(tx, refundEvent(record, audit.EventRefundCompleted, audit.OutcomeSuccess, "refund "+record.ID))
			if err != nil {
				return err
			}
			if record.Unbooked {
				return nil
			}
			return transition.Apply(tx, record.TransactionID, models.TransactionRefunded, refundSource)
		})
	case plugin.RefundFailed:
		log.Printf("refund %s of transaction %s failed: %s", record.ID, record.TransactionID, result.FailureReason)
		return p.DB.Transaction(func(tx *gorm.DB) error {
			update := tx.Model(&models.RefundRecord{}).
				Where("id = ? AND status = ?", record.ID, plugin.RefundPending).
				Updates(map[string]any{"status": plugin.RefundFailed, "failure_reason": result.FailureReason})
			if update.Error != nil || update.RowsAffected == 0 {
				return update.Error
			}
			details := "refund " + record.ID + ": " + result.FailureReason
			return audit.Record(tx, refundEvent(record, audit.EventRefundFailed, audit.OutcomeFailure, details))
		})
	default:
		if reference == "" {
			return nil
		}
		return p.DB.Model(&models.RefundRecord{}).
			Where("id = ? AND status = ?", record.ID, plugin.RefundPending).
			Update("external_reference", reference).Error
	}
}

func refundEvent(record models.RefundRecord, eventType string, outcome string, details string) models.AuditEvent {
	return models.AuditEvent{
		EventType:  eventType,
		ActorType:  audit.ActorSystem,
		ActorID:    refundSource,
		EntityType: audit.EntityTransaction,
		EntityID:   record.TransactionID,
		Outcome:    outcome,
		Details:    details,
	}
}
