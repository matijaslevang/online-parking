package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// RefundRecord is the refund of one payment attempt (full refund only), so there is at most one per attempt.
// Unbooked means the customer was charged but the PSP could not book the payment as the successful payment
// of its transaction. Such a refund does not change the transaction status.
// ExternalReference is the provider's refund id.
type RefundRecord struct {
	ID                string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TransactionID     string          `gorm:"type:uuid;not null;index"`
	AttemptID         string          `gorm:"type:uuid;not null;uniqueIndex"`
	Type              string          `gorm:"not null"`
	Status            string          `gorm:"not null;index"`
	Unbooked          bool            `gorm:"not null;default:false"`
	Amount            decimal.Decimal `gorm:"type:numeric(19,4);not null"`
	Currency          string          `gorm:"type:varchar(3);not null"`
	Reason            string
	ExternalReference string
	FailureReason     string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
