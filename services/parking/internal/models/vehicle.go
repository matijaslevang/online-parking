package models

import "time"

type Vehicle struct {
	ID           uint
	OwnerUserID  string `gorm:"not null;uniqueIndex:idx_vehicle_owner_plate,priority:1"`
	LicencePlate string `gorm:"not null;uniqueIndex:idx_vehicle_owner_plate,priority:2"`
	Label        string `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
