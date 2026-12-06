package models

import "time"

// TransactionStatusHistory keeps every status change of a transaction. Source says what caused it.
type TransactionStatusHistory struct {
	ID            uint      `gorm:"primaryKey"`
	TransactionID string    `gorm:"type:uuid;not null;index"`
	OldStatus     string    `gorm:"not null"`
	NewStatus     string    `gorm:"not null"`
	Source        string    `gorm:"not null"`
	ChangedAt     time.Time `gorm:"not null"`
}
