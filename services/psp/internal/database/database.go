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
		&models.AuditEvent{},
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

	if err := makeAuditLogAppendOnly(db); err != nil {
		return err
	}

	// STAN is a 6-digit number, so the sequence starts again after 999999. The bank also uses the timestamp
	// to tell requests apart, so a repeated STAN is not a problem.
	return db.Exec(`CREATE SEQUENCE IF NOT EXISTS stan_sequence MINVALUE 1 MAXVALUE 999999 CYCLE`).Error
}

// makeAuditLogAppendOnly rejects UPDATE and DELETE on audit_events (PCI DSS 10.3.2), even from a bug or an SQL injection.
func makeAuditLogAppendOnly(db *gorm.DB) error {
	err := db.Exec(`CREATE OR REPLACE FUNCTION forbid_audit_change() RETURNS trigger AS $$
		BEGIN
			RAISE EXCEPTION 'audit_events is append-only';
		END;
		$$ LANGUAGE plpgsql`).Error
	if err != nil {
		return err
	}
	err = db.Exec(`DROP TRIGGER IF EXISTS audit_events_append_only ON audit_events`).Error
	if err != nil {
		return err
	}
	return db.Exec(`CREATE TRIGGER audit_events_append_only BEFORE UPDATE OR DELETE ON audit_events
		FOR EACH ROW EXECUTE FUNCTION forbid_audit_change()`).Error
}
