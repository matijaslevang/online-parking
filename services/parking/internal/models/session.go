package models

import "time"

type SessionStatus string

const (
	SessionStatusActive    SessionStatus = "ACTIVE"
	SessionStatusExpired   SessionStatus = "EXPIRED"
	SessionStatusCancelled SessionStatus = "CANCELLED"
)

type ReminderStatus string

const (
	ReminderStatusPending   ReminderStatus = "PENDING"
	ReminderStatusSent      ReminderStatus = "SENT"
	ReminderStatusCancelled ReminderStatus = "CANCELLED"
)

// ParkingSession is created only after a verified successful payment.
// Version increments when expiry changes so a concurrent extension or a stale reminder can be rejected.
type ParkingSession struct {
	ID                uint
	OwnerUserID       string        `gorm:"not null;index:idx_session_owner_status,priority:1"`
	VehicleID         uint          `gorm:"not null;index"`
	ParkingLocationID uint          `gorm:"not null;index"`
	InitialOrderID    uint          `gorm:"not null;uniqueIndex"`
	LicencePlate      string        `gorm:"not null"`
	StartsAt          time.Time     `gorm:"not null"`
	ExpiresAt         time.Time     `gorm:"not null;index"`
	Status            SessionStatus `gorm:"not null;index:idx_session_owner_status,priority:2"`
	ExtensionCount    int           `gorm:"not null"`
	Version           int           `gorm:"not null;default:1"`
	CreatedAt         time.Time
	UpdatedAt         time.Time

	Vehicle         Vehicle         `gorm:"foreignKey:VehicleID"`
	ParkingLocation ParkingLocation `gorm:"foreignKey:ParkingLocationID"`
}

// ExpiryReminder is safe to deliver late: ExpiresAtSnapshot and SessionVersion show whether expiry already moved.
type ExpiryReminder struct {
	ID                uint
	ParkingSessionID  uint           `gorm:"not null;index"`
	SendAt            time.Time      `gorm:"not null;index"`
	ExpiresAtSnapshot time.Time      `gorm:"not null"`
	SessionVersion    int            `gorm:"not null"`
	Status            ReminderStatus `gorm:"not null;index"`
	AttemptCount      int            `gorm:"not null"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
