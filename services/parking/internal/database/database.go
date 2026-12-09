package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"parking/internal/models"
)

func Connect(databaseURL string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		// Converts database errors such as unique violations into gorm errors like gorm.ErrDuplicatedKey.
		TranslateError: true,
	})
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.ParkingLocation{},
		&models.RateBand{},
		&models.Vehicle{},
		&models.ParkingOrder{},
		&models.PaymentAttempt{},
		&models.ParkingSession{},
		&models.ExpiryReminder{},
		&models.AuditEvent{},
	)
}
