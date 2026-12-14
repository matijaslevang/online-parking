package card

import (
	"testing"
	"time"
)

var now = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

func TestValidateAcceptsValidForm(t *testing.T) {
	form := Form{PAN: "4111 1111 1111 1111", ExpiryDate: "12/29", SecurityCode: "123", CardHolderName: "  ana   anic "}
	details, fieldErrors := Validate(form, now)
	if len(fieldErrors) != 0 {
		t.Fatalf("unexpected errors %v", fieldErrors)
	}
	if details.PAN != "4111111111111111" || details.ExpiryMonth != 12 || details.ExpiryYear != 2029 || details.CardHolderName != "ANA ANIC" {
		t.Errorf("unexpected details %+v", details)
	}
}

func TestValidateRejectsInvalidFields(t *testing.T) {
	cases := []struct {
		form  Form
		field string
	}{
		{Form{PAN: "4111111111111112", ExpiryDate: "12/29", SecurityCode: "123", CardHolderName: "Ana Anic"}, "pan"},
		{Form{PAN: "4111", ExpiryDate: "12/29", SecurityCode: "123", CardHolderName: "Ana Anic"}, "pan"},
		{Form{PAN: "378282246310005", ExpiryDate: "12/29", SecurityCode: "123", CardHolderName: "Ana Anic"}, "pan"},
		{Form{PAN: "4111111111111111", ExpiryDate: "13/29", SecurityCode: "123", CardHolderName: "Ana Anic"}, "expiryDate"},
		{Form{PAN: "4111111111111111", ExpiryDate: "12/2029", SecurityCode: "123", CardHolderName: "Ana Anic"}, "expiryDate"},
		{Form{PAN: "4111111111111111", ExpiryDate: "11/26", SecurityCode: "123", CardHolderName: "Ana Anic"}, "expiryDate"},
		{Form{PAN: "4111111111111111", ExpiryDate: "12/29", SecurityCode: "12", CardHolderName: "Ana Anic"}, "securityCode"},
		{Form{PAN: "4111111111111111", ExpiryDate: "12/29", SecurityCode: "123", CardHolderName: "Ana2"}, "cardHolderName"},
	}
	for _, testCase := range cases {
		_, fieldErrors := Validate(testCase.form, now)
		if _, found := fieldErrors[testCase.field]; !found || len(fieldErrors) != 1 {
			t.Errorf("Validate(%+v) = %v, expected only an error for %s", testCase.form, fieldErrors, testCase.field)
		}
	}
}

func TestCardIsValidUntilEndOfExpiryMonth(t *testing.T) {
	if IsExpired(12, 2026, now) {
		t.Error("a card expiring 12/26 must be valid in December 2026")
	}
	if !IsExpired(11, 2026, now) {
		t.Error("a card expiring 11/26 must be expired in December 2026")
	}
}

func TestDetectBrand(t *testing.T) {
	cases := map[string]string{
		"4111111111111111": BrandVisa,
		"5555555555554444": BrandMastercard,
		"2221000000000009": BrandMastercard,
		"9891000000000003": BrandDinaCard,
		"378282246310005":  "",
	}
	for pan, expected := range cases {
		if brand := DetectBrand(pan); brand != expected {
			t.Errorf("DetectBrand(%s) = %q, expected %q", pan, brand, expected)
		}
	}
}

func TestSecurityCode(t *testing.T) {
	code := SecurityCode("key", "4111111111111111", 12, 2029)
	if !securityCodePattern.MatchString(code) {
		t.Fatalf("security code must have 3 digits, got %q", code)
	}
	if !SecurityCodeMatches("key", "4111111111111111", 12, 2029, code) {
		t.Error("the derived security code must match")
	}
	if SecurityCode("key", "4111111111111111", 11, 2029) == code || SecurityCode("other key", "4111111111111111", 12, 2029) == code {
		t.Error("the security code must depend on the expiry date and the key")
	}
}

func TestMask(t *testing.T) {
	pan := "4111111111111111"
	if masked := Mask(BIN(pan), LastFour(pan)); masked != "41111111******1111" {
		t.Errorf("unexpected mask %s", masked)
	}
}

func TestDevelopmentCardNumbersAreValid(t *testing.T) {
	for _, pan := range []string{"4111111111111111", "5555555555554444", "9891000000000003"} {
		if !PassesLuhn(pan) || DetectBrand(pan) == "" {
			t.Errorf("development card %s must pass Luhn and have an accepted brand", pan)
		}
	}
}
