package ipsqr

import "testing"

func TestGenerate(t *testing.T) {
	payload := Generate(Payment{
		AccountNumber:  "265000000000000104",
		RecipientName:  "Parking Novi Sad",
		AmountRSDMinor: 15000,
		PaymentCode:    PaymentCodePurchase,
		Purpose:        "Parking",
		Reference:      "0012345678901234567890",
	})
	expected := "K:PR|V:01|C:1|R:265000000000000104|N:Parking Novi Sad|I:RSD150,00|SF:221|S:Parking|RO:0012345678901234567890"
	if payload != expected {
		t.Errorf("got %q, expected %q", payload, expected)
	}
}

func TestFormatAmount(t *testing.T) {
	cases := map[int64]string{1: "RSD0,01", 15000: "RSD150,00", 123456: "RSD1234,56"}
	for amountMinor, expected := range cases {
		if actual := FormatAmount(amountMinor); actual != expected {
			t.Errorf("FormatAmount(%d) = %q, expected %q", amountMinor, actual, expected)
		}
	}
}
