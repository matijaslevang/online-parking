package models

import "time"

type OrderType string

const (
	OrderTypeInitial   OrderType = "INITIAL"
	OrderTypeExtension OrderType = "EXTENSION"
)

type OrderStatus string

const (
	OrderStatusCreated                OrderStatus = "CREATED"
	OrderStatusAwaitingPayment        OrderStatus = "AWAITING_PAYMENT"
	OrderStatusPaid                   OrderStatus = "PAID"
	OrderStatusFailed                 OrderStatus = "FAILED"
	OrderStatusCancelled              OrderStatus = "CANCELLED"
	OrderStatusRefundPending          OrderStatus = "REFUND_PENDING"
	OrderStatusRefunded               OrderStatus = "REFUNDED"
	OrderStatusRequiresReconciliation OrderStatus = "REQUIRES_RECONCILIATION"
)

type PaymentStatus string

const (
	PaymentStatusInitialized   PaymentStatus = "INITIALIZED"
	PaymentStatusPending       PaymentStatus = "PENDING"
	PaymentStatusSucceeded     PaymentStatus = "SUCCEEDED"
	PaymentStatusFailed        PaymentStatus = "FAILED"
	PaymentStatusCancelled     PaymentStatus = "CANCELLED"
	PaymentStatusUnknown       PaymentStatus = "UNKNOWN"
	PaymentStatusRefundPending PaymentStatus = "REFUND_PENDING"
	PaymentStatusRefunded      PaymentStatus = "REFUNDED"
)

// ParkingOrder is one purchase. An extension is a new order linked to an existing session.
// AmountMinor uses the same minor-unit convention as rate bands and is always stored with Currency.
type ParkingOrder struct {
	ID                uint
	OwnerUserID       string      `gorm:"not null;index"`
	VehicleID         uint        `gorm:"not null;index"`
	ParkingLocationID uint        `gorm:"not null;index"`
	ParkingSessionID  *uint       `gorm:"index"`
	OrderType         OrderType   `gorm:"not null"`
	DurationMinutes   int         `gorm:"not null"`
	AmountMinor       int64       `gorm:"not null"`
	Currency          string      `gorm:"not null;size:3"`
	Status            OrderStatus `gorm:"not null;index:idx_order_status_created,priority:1"`
	IdempotencyKey    string      `gorm:"not null;uniqueIndex"`
	CreatedAt         time.Time   `gorm:"index:idx_order_status_created,priority:2"`
	UpdatedAt         time.Time
}

// PaymentAttempt records PSP identifiers only. Card data is never stored here.
type PaymentAttempt struct {
	ID               uint
	ParkingOrderID   uint          `gorm:"not null;index"`
	MerchantOrderID  string        `gorm:"not null;uniqueIndex"`
	PSPTransactionID string        `gorm:"index"`
	AmountMinor      int64         `gorm:"not null"`
	Currency         string        `gorm:"not null;size:3"`
	Status           PaymentStatus `gorm:"not null;index:idx_payment_status_created,priority:1"`
	RefundReference  string        `gorm:"not null"`
	CreatedAt        time.Time     `gorm:"index:idx_payment_status_created,priority:2"`
	UpdatedAt        time.Time
}
