package models

import "time"

const (
	PaymentMethodCard = "CARD"
	PaymentMethodQR   = "QR"
)

const (
	PaymentCreated = "CREATED"
	PaymentSuccess = "SUCCESS"
	PaymentFailed  = "FAILED"
	PaymentExpired = "EXPIRED"
)

// Payment is one payment requested by the PSP. PaymentID is the public id in the payment URL.
// MerchantID + STAN + PSPTimestamp identify the PSP request, so a repeated request returns the same payment.
// PSPNotifiedAt is set when the PSP accepted the final status (see pspnotify.Notifier).
type Payment struct {
	ID                  uint      `gorm:"primaryKey"`
	PaymentID           string    `gorm:"size:20;not null;uniqueIndex"`
	MerchantID          uint      `gorm:"not null;uniqueIndex:idx_psp_request"`
	STAN                string    `gorm:"size:6;not null;uniqueIndex:idx_psp_request"`
	PSPTimestamp        time.Time `gorm:"not null;uniqueIndex:idx_psp_request"`
	AmountMinor         int64     `gorm:"not null"`
	Currency            string    `gorm:"size:3;not null"`
	Method              string    `gorm:"not null"`
	Status              string    `gorm:"not null;index"`
	ReturnURL           string    `gorm:"not null"`
	ExpiresAt           time.Time `gorm:"not null"`
	PayerAccountID      *uint
	GlobalTransactionID string `gorm:"index"`
	AcquirerTimestamp   *time.Time
	FailureReason       string
	PSPNotifiedAt       *time.Time `gorm:"index"`
	CreatedAt           time.Time
	UpdatedAt           time.Time

	Merchant Merchant
}
