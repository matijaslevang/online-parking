package models

import "time"

// Account is a bank account of a customer or a merchant.
// Customer accounts are linked to the Keycloak username, because Keycloak user ids change with every realm import.
// Amounts are minor units with two decimal places (100 = 1.00).
type Account struct {
	ID            uint   `gorm:"primaryKey"`
	Number        string `gorm:"size:18;not null;uniqueIndex"`
	HolderName    string `gorm:"not null"`
	OwnerUsername string `gorm:"index"`
	BalanceMinor  int64  `gorm:"not null"`
	Currency      string `gorm:"size:3;not null"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
