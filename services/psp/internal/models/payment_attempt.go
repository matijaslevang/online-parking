package models

import "time"

// PaymentAttempt is one try to pay a transaction with a payment method.
// At most one attempt per transaction can be INITIATED or PENDING (partial unique index, see database.Migrate).
// STAN (6 digits) and CreatedAt identify the attempt at the bank.
// ExternalID is the provider's order id, ExternalReference is the provider's payment id (for example the PayPal capture id).
type PaymentAttempt struct {
	ID                string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TransactionID     string `gorm:"type:uuid;not null;uniqueIndex:idx_attempt_number"`
	AttemptNo         int    `gorm:"not null;uniqueIndex:idx_attempt_number"`
	PaymentMethodID   uint   `gorm:"not null"`
	Status            string `gorm:"not null"`
	STAN              string `gorm:"size:6;not null;default:''"`
	ExternalID        string
	ExternalReference string
	RedirectURL       string
	FailureReason     string
	ExpiresAt         time.Time `gorm:"not null"`
	FinishedAt        *time.Time
	CreatedAt         time.Time
}
