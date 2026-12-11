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
	// Refunds were unique per transaction before. AutoMigrate then creates the plain index under the same name.
	err := db.Exec(`DROP INDEX IF EXISTS idx_refund_records_transaction_id`).Error
	if err != nil {
		return err
	}

	err = db.AutoMigrate(
		&models.Client{},
		&models.ApiKey{},
		&models.PaymentMethod{},
		&models.ClientPaymentMethod{},
		&models.PspTransaction{},
		&models.TransactionStatusHistory{},
		&models.PaymentAttempt{},
		&models.CallbackDelivery{},
		&models.RefundRecord{},
	)
	if err != nil {
		return err
	}

	// Allows only one active attempt per transaction, even when two requests arrive at the same time.
	err = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_one_active_attempt
		ON payment_attempts (transaction_id) WHERE status IN ('INITIATED', 'PENDING')`).Error
	if err != nil {
		return err
	}

	// STAN is a 6-digit number, so the sequence starts again after 999999. The bank also uses the timestamp
	// to tell requests apart, so a repeated STAN is not a problem.
	return db.Exec(`CREATE SEQUENCE IF NOT EXISTS stan_sequence MINVALUE 1 MAXVALUE 999999 CYCLE`).Error
}
