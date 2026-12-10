package database

import (
	"errors"

	"gorm.io/gorm"

	"bank/internal/models"
)

// Account numbers have valid mod 97 control digits, so they pass IPS QR validation.
var defaultCustomerAccounts = []models.Account{
	{Number: "265000000000000298", HolderName: "Ana Anić", OwnerUsername: "customer1", BalanceMinor: 5000000, Currency: "RSD"},
	{Number: "265000000000000395", HolderName: "Marko Marković", OwnerUsername: "customer2", BalanceMinor: 100000, Currency: "RSD"},
}

var defaultMerchantAccount = models.Account{Number: "265000000000000104", HolderName: "Parking Novi Sad", BalanceMinor: 0, Currency: "RSD"}

const defaultMerchantID = "PARKING-NS"

// Seed inserts development accounts and the parking merchant. Existing rows are never changed,
// so balances stay as they are after payments.
func Seed(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, account := range defaultCustomerAccounts {
			if err := tx.Where("number = ?", account.Number).FirstOrCreate(&account).Error; err != nil {
				return err
			}
		}

		merchantAccount := defaultMerchantAccount
		if err := tx.Where("number = ?", merchantAccount.Number).FirstOrCreate(&merchantAccount).Error; err != nil {
			return err
		}

		var merchant models.Merchant
		err := tx.Where("merchant_id = ?", defaultMerchantID).First(&merchant).Error
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return tx.Create(&models.Merchant{MerchantID: defaultMerchantID, Name: merchantAccount.HolderName, AccountID: merchantAccount.ID}).Error
	})
}
