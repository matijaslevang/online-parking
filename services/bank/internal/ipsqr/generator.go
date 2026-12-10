package ipsqr

import (
	"fmt"
	"strings"
)

// Payment code 221: payment for goods and services (final consumption), from the NBS list of payment codes.
const PaymentCodePurchase = "221"

// Payment holds the data of an NBS IPS "scan and pay" QR code (type PR: payment at a point of sale).
type Payment struct {
	AccountNumber  string // 18 digits, recipient (merchant) account
	RecipientName  string // max 70 characters
	AmountRSDMinor int64  // IPS supports only RSD
	PaymentCode    string // 3 digits
	Purpose        string // max 35 characters
	Reference      string // model (2 digits) + reference number
}

// Generate builds the QR text in the NBS IPS format, for example:
// K:PR|V:01|C:1|R:265000000000000104|N:Parking Novi Sad|I:RSD150,00|SF:221|S:Parking|RO:0012345
func Generate(payment Payment) string {
	tags := []string{
		"K:PR",
		"V:01",
		"C:1",
		"R:" + payment.AccountNumber,
		"N:" + payment.RecipientName,
		"I:" + FormatAmount(payment.AmountRSDMinor),
		"SF:" + payment.PaymentCode,
		"S:" + payment.Purpose,
		"RO:" + payment.Reference,
	}
	return strings.Join(tags, "|")
}

// FormatAmount writes the amount the IPS way: currency, then the amount with a decimal comma (RSD150,00).
func FormatAmount(amountMinor int64) string {
	return fmt.Sprintf("RSD%d,%02d", amountMinor/100, amountMinor%100)
}
