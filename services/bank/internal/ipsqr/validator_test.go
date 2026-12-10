package ipsqr

import "testing"

const base = "K:PR|V:01|C:1|R:265000000000000104|N:Parking Novi Sad"

func TestValidateAcceptsGeneratedCode(t *testing.T) {
	generated := Payment{
		AccountNumber:  "265000000000000104",
		RecipientName:  "Parking Novi Sad",
		AmountRSDMinor: 15000,
		PaymentCode:    PaymentCodePurchase,
		Purpose:        "Online placanje",
		Reference:      "0060696757317502441255",
	}
	parsed, err := Validate(Generate(generated))
	if err != nil {
		t.Fatalf("generated code rejected: %v", err)
	}
	if parsed != generated {
		t.Errorf("got %+v, expected %+v", parsed, generated)
	}
}

func TestValidate(t *testing.T) {
	// Expected results match the official NBS validator for the same input.
	cases := map[string]bool{
		base + "|I:RSD150,00|SF:221": true,
		base + "|I:RSD150,5|SF:221":  true,
		base + "|I:RSD150,|SF:221":   true,
		"K:PR|V:01|C:1|N:Parking Novi Sad|R:265000000000000104|I:RSD150,00|SF:221": true,
		base + "|I:RSD150,00|SF:221|RO:00ABC":                                      true,
		base + "|I:RSD150,00|SF:221|RO:97821234":                                   true,
		base + "|I:RSD150|SF:221":                                                  false,
		base + "|I:EUR150,00|SF:221":                                               false,
		base + "|I:RSD0,00|SF:221":                                                 false,
		base + "|I:RSD150,00":                                                      false,
		base + "|I:RSD150,00|SF:321":                                               false,
		base + "|I:RSD150,00|SF:221|S:123456789012345678901234567890123456":        false,
		base + "|I:RSD150,00|SF:221|RO:9712345":                                    false,
		base + "|I:RSD150,00|SF:221|X:1":                                           false,
		base + "|I:RSD150,00|SF:221|SF:221":                                        false,
		"K:PT|V:01|C:1|R:265000000000000104|N:Parking Novi Sad|I:RSD150,00|SF:221": false,
		"K:PR|V:01|C:1|R:265000000000000105|N:Parking Novi Sad|I:RSD150,00|SF:221": false,
		"K:PR|V:01|C:1|R:265000000000000104|N:|I:RSD150,00|SF:221":                 false,
		"not a qr code": false,
	}
	for text, expectedValid := range cases {
		_, err := Validate(text)
		if (err == nil) != expectedValid {
			t.Errorf("Validate(%q): error %v, expected valid=%v", text, err, expectedValid)
		}
	}
}
