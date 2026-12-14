package models

import "time"

// Card is a payment card issued by the bank for an account. The PAN and security code are never stored:
// the card is found by a keyed hash of the PAN, and the security code is derived when needed (card.SecurityCode).
// BIN and LastFour are kept for the masked PAN (see card.Mask).
type Card struct {
	ID          uint   `gorm:"primaryKey"`
	AccountID   uint   `gorm:"not null;index"`
	PANHash     string `gorm:"not null;uniqueIndex"`
	BIN         string `gorm:"not null"`
	LastFour    string `gorm:"not null"`
	Brand       string `gorm:"not null"`
	HolderName  string `gorm:"not null"`
	ExpiryMonth int    `gorm:"not null"`
	ExpiryYear  int    `gorm:"not null"`
	CreatedAt   time.Time

	Account Account
}
