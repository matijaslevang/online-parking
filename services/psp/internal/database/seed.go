package database

import (
	"log"

	"gorm.io/gorm"

	"psp/internal/models"
	"psp/internal/plugin"
)

// SyncPaymentMethods makes the supported payment methods match the installed plugins:
// a method is active only while its plugin is installed, and every client gets each active method.
// Existing client choices are kept.
func SyncPaymentMethods(db *gorm.DB, registry *plugin.Registry) error {
	for _, installedPlugin := range registry.All() {
		method := models.PaymentMethod{Code: installedPlugin.MethodCode()}
		update := models.PaymentMethod{DisplayName: installedPlugin.DisplayName(), Active: true}
		if err := db.Where("code = ?", method.Code).Assign(update).FirstOrCreate(&method).Error; err != nil {
			return err
		}
	}

	var activeMethods []models.PaymentMethod
	if err := db.Where("active = ?", true).Find(&activeMethods).Error; err != nil {
		return err
	}
	for _, method := range activeMethods {
		if registry.Has(method.Code) {
			continue
		}
		if err := db.Model(&method).Update("active", false).Error; err != nil {
			return err
		}
		log.Printf("plugin for payment method %s is not installed, method deactivated", method.Code)
	}

	return db.Exec(`INSERT INTO client_payment_methods (client_id, payment_method_id, active)
		SELECT clients.id, payment_methods.id, true FROM clients CROSS JOIN payment_methods
		WHERE payment_methods.active = true
		ON CONFLICT (client_id, payment_method_id) DO NOTHING`).Error
}
