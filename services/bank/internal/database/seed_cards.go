package database

import (
	"fmt"
	"io"

	"gorm.io/gorm"

	"bank/internal/card"
	"bank/internal/models"
)

type testCard struct {
	AccountNumber string
	PAN           string
	ExpiryMonth   int
	ExpiryYear    int
	HolderName    string
}

// Development cards for the seeded customer accounts (see docs/card-payment.md).
var defaultCards = []testCard{
	{AccountNumber: "265000000000000298", PAN: "4111111111111111", ExpiryMonth: 12, ExpiryYear: 2029, HolderName: "ANA ANIC"},
	{AccountNumber: "265000000000000298", PAN: "5555555555554444", ExpiryMonth: 6, ExpiryYear: 2028, HolderName: "ANA ANIC"},
	{AccountNumber: "265000000000000395", PAN: "9891000000000003", ExpiryMonth: 3, ExpiryYear: 2030, HolderName: "MARKO MARKOVIC"},
}

// SeedCards issues the development cards. Existing cards are never changed.
func SeedCards(db *gorm.DB, cardDataKey string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, testCard := range defaultCards {
			var account models.Account
			if err := tx.Where("number = ?", testCard.AccountNumber).First(&account).Error; err != nil {
				return err
			}

			issuedCard := models.Card{
				AccountID:   account.ID,
				PANHash:     card.HashPAN(cardDataKey, testCard.PAN),
				BIN:         card.BIN(testCard.PAN),
				LastFour:    card.LastFour(testCard.PAN),
				Brand:       card.DetectBrand(testCard.PAN),
				HolderName:  testCard.HolderName,
				ExpiryMonth: testCard.ExpiryMonth,
				ExpiryYear:  testCard.ExpiryYear,
			}
			if err := tx.Where("pan_hash = ?", issuedCard.PANHash).FirstOrCreate(&issuedCard).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// PrintTestCards writes the development cards with their security codes, which depend on the card data key.
// It is for the terminal only (service test-cards); security codes must never go to the service log.
func PrintTestCards(w io.Writer, cardDataKey string) {
	fmt.Fprintln(w, "Development cards (only for this CARD_DATA_KEY):")
	for _, testCard := range defaultCards {
		fmt.Fprintf(w, "  %s  %02d/%02d  CVV %s  %s\n", testCard.PAN, testCard.ExpiryMonth, testCard.ExpiryYear%100,
			card.SecurityCode(cardDataKey, testCard.PAN, testCard.ExpiryMonth, testCard.ExpiryYear), testCard.HolderName)
	}
}
