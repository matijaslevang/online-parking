package models

import (
	"slices"
	"time"

	"github.com/shopspring/decimal"
)

const (
	TransactionCreated       = "CREATED"
	TransactionPending       = "PENDING"
	TransactionSuccess       = "SUCCESS"
	TransactionFailed        = "FAILED"
	TransactionExpired       = "EXPIRED"
	TransactionRefundPending = "REFUND_PENDING"
	TransactionRefunded      = "REFUNDED"
)

var allowedTransitions = map[string][]string{
	TransactionCreated:       {TransactionPending, TransactionExpired},
	TransactionPending:       {TransactionSuccess, TransactionFailed, TransactionExpired},
	TransactionSuccess:       {TransactionRefundPending},
	TransactionRefundPending: {TransactionRefunded},
}

type PspTransaction struct {
	ID                string          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ClientID          uint            `gorm:"not null;uniqueIndex:idx_client_order"`
	MerchantOrderID   string          `gorm:"not null;uniqueIndex:idx_client_order"`
	Amount            decimal.Decimal `gorm:"type:numeric(19,4);not null"`
	Currency          string          `gorm:"type:varchar(3);not null"`
	MerchantTimestamp time.Time       `gorm:"not null"`
	Status            string          `gorm:"not null"`
	Version           int64           `gorm:"not null;default:0"`
	ExpiresAt         time.Time       `gorm:"not null"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// CanTransitionTo reports whether the status change is allowed. Final statuses have no transitions.
func (transaction PspTransaction) CanTransitionTo(newStatus string) bool {
	return slices.Contains(allowedTransitions[transaction.Status], newStatus)
}
