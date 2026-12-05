package models

import "time"

const (
	ApiKeyActive  = "ACTIVE"
	ApiKeyRevoked = "REVOKED"
	ApiKeyExpired = "EXPIRED"
)

type ApiKey struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	ClientID   uint       `gorm:"not null;index" json:"clientId"`
	KeyPrefix  string     `gorm:"not null;uniqueIndex" json:"keyPrefix"`
	KeyHash    string     `gorm:"not null" json:"-"`
	Status     string     `gorm:"not null" json:"status"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	ExpiresAt  *time.Time `json:"expiresAt"`
}
