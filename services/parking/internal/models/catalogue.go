package models

import "time"

// Rate amounts are minor currency units with two decimal places (100 = 1.00), stored with the currency.

type ParkingLocation struct {
	ID         uint
	Name       string `gorm:"not null;uniqueIndex"`
	Street     string `gorm:"not null"`
	StreetFrom string `gorm:"not null"`
	StreetTo   string `gorm:"not null"`
	ZoneType   string `gorm:"not null;size:5"`
	// Lot codes of JKP Parking servis, comma separated, for example "783,784".
	LotCodes string `gorm:"not null;default:''"`
	// GeoJSON geometry (MultiLineString of the street section or Point of a plateau), empty when unknown.
	Geometry string `gorm:"type:text;not null;default:''"`
	// True when the geometry shows the whole street because the exact part could not be located.
	GeometryApproximate     bool   `gorm:"not null;default:false"`
	SourceDocument          string `gorm:"not null;default:''"`
	Verified                bool   `gorm:"not null;default:false"`
	Description             string `gorm:"not null"`
	TimeZone                string `gorm:"not null"`
	Active                  bool   `gorm:"not null"`
	Currency                string `gorm:"not null;size:3"`
	MinDurationMinutes      int    `gorm:"not null"`
	MaxDurationMinutes      int    `gorm:"not null"`
	MaxTotalDurationMinutes int    `gorm:"not null"`
	ExtensionAllowed        bool   `gorm:"not null"`
	MaxExtensionCount       int    `gorm:"not null"`
	ChargingStartMinute     int    `gorm:"not null"`
	ChargingEndMinute       int    `gorm:"not null"`
	CreatedAt               time.Time
	UpdatedAt               time.Time

	RateBands []RateBand `gorm:"foreignKey:ParkingLocationID"`
}

type RateBand struct {
	ID                uint
	ParkingLocationID uint   `gorm:"not null;index"`
	StartMinute       int    `gorm:"not null"`
	EndMinute         int    `gorm:"not null"`
	UnitMinutes       int    `gorm:"not null"`
	AmountMinor       int64  `gorm:"not null"`
	Currency          string `gorm:"not null;size:3"`
}

// TableName keeps parking-location rates separate from legacy zone rates during the catalogue migration.
func (RateBand) TableName() string {
	return "parking_rate_bands"
}
