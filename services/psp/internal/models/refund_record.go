package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// RefundRecord is the refund of one transaction. There is at most one per transaction (full refund only).
// ExternalReference is the provider's refund id.
type RefundRecord struct {
	ID                string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TransactionID     string          `gorm:"type:uuid;not null;uniqueIndex"`
	AttemptID         string          `gorm:"type:uuid;not null"`
	Type              string          `gorm:"not null"`
	Status            string          `gorm:"not null;index"`
	Amount            decimal.Decimal `gorm:"type:numeric(19,4);not null"`
	Currency          string          `gorm:"type:varchar(3);not null"`
	Reason            string
	ExternalReference string
	FailureReason     string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
