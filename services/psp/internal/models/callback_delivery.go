package models

import "time"

const (
	DeliveryPending   = "PENDING"
	DeliveryDelivered = "DELIVERED"
	DeliveryGaveUp    = "GAVE_UP"
	DeliverySkipped   = "SKIPPED"
)

// CallbackDelivery is one status callback to a client. Status is the transaction status being reported.
// There is one row per transaction and status, created in the same database transaction as the status change.
type CallbackDelivery struct {
	ID            uint      `gorm:"primaryKey"`
	TransactionID string    `gorm:"type:uuid;not null;uniqueIndex:idx_delivery_status"`
	Status        string    `gorm:"not null;uniqueIndex:idx_delivery_status"`
	State         string    `gorm:"not null;index"`
	Attempts      int       `gorm:"not null;default:0"`
	NextAttemptAt time.Time `gorm:"not null;index"`
	LastError     string
	DeliveredAt   *time.Time
	CreatedAt     time.Time
}
