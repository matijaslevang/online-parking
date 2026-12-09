package models

import "time"

type AuditEvent struct {
	ID            uint
	EntityType    string `gorm:"not null;index"`
	EntityID      string `gorm:"not null;index"`
	EventType     string `gorm:"not null"`
	CorrelationID string `gorm:"not null;index"`
	ActorID       string `gorm:"not null"`
	Metadata      string `gorm:"not null"`
	CreatedAt     time.Time
}
