package models

import "time"

type Vehicle struct {
	ID           uint
	OwnerUserID  string `gorm:"not null;index"`
	LicencePlate string `gorm:"not null;uniqueIndex"`
	Label        string `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
