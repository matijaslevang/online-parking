package models

import "time"

// AuditEvent is one row of the audit log. Rows are never changed or deleted (database trigger, see database.Migrate).
// Details must never contain secrets (api keys, passwords, callback secrets).
type AuditEvent struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	EventType  string    `gorm:"not null;index" json:"eventType"`
	ActorType  string    `gorm:"not null" json:"actorType"`
	ActorID    string    `gorm:"not null;index" json:"actorId"`
	EntityType string    `gorm:"not null;index:idx_audit_entity" json:"entityType"`
	EntityID   string    `gorm:"not null;index:idx_audit_entity" json:"entityId"`
	Outcome    string    `gorm:"not null" json:"outcome"`
	Origin     string    `gorm:"not null" json:"origin"`
	Details    string    `gorm:"not null;default:''" json:"details"`
	CreatedAt  time.Time `gorm:"not null;index" json:"createdAt"`
}
