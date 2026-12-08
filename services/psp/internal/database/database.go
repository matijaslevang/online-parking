package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"psp/internal/models"
)

func Connect(databaseURL string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.Client{},
		&models.ApiKey{},
		&models.PaymentMethod{},
		&models.ClientPaymentMethod{},
		&models.PspTransaction{},
		&models.TransactionStatusHistory{},
		&models.PaymentAttempt{},
		&models.CallbackDelivery{},
	)
	if err != nil {
		return err
	}

	// Allows only one active attempt per transaction, even when two requests arrive at the same time.
	return db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_one_active_attempt
		ON payment_attempts (transaction_id) WHERE status IN ('INITIATED', 'PENDING')`).Error
}
