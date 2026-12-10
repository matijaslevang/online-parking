package models

import "time"

// Merchant is a seller with a contract with the bank. The PSP sends MerchantID with every payment request.
type Merchant struct {
	ID         uint   `gorm:"primaryKey"`
	MerchantID string `gorm:"not null;uniqueIndex"`
	Name       string `gorm:"not null"`
	AccountID  uint   `gorm:"not null"`
	Account    Account
	CreatedAt  time.Time
}
