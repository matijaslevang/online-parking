package database

import (
	"gorm.io/gorm"

	"psp/internal/models"
)

var defaultPaymentMethods = []models.PaymentMethod{
	{Code: "CARD", DisplayName: "Card", Active: true},
	{Code: "QR", DisplayName: "QR code (IPS)", Active: true},
	{Code: "PAYPAL", DisplayName: "PayPal", Active: true},
	{Code: "CRYPTO", DisplayName: "Cryptocurrency", Active: true},
}

func SeedPaymentMethods(db *gorm.DB) error {
	for _, method := range defaultPaymentMethods {
		err := db.Where("code = ?", method.Code).FirstOrCreate(&method).Error
		if err != nil {
			return err
		}
	}
	return nil
}
