// Package card validates the data entered on the card payment form and protects stored card data.
package card

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	BrandVisa       = "VISA"
	BrandMastercard = "MASTERCARD"
	BrandDinaCard   = "DINACARD"
)

var (
	expiryDatePattern   = regexp.MustCompile(`^(\d{2})/(\d{2})$`)
	securityCodePattern = regexp.MustCompile(`^\d{3}$`)
)

// Form is the data the customer enters on the payment page.
type Form struct {
	PAN            string
	ExpiryDate     string
	SecurityCode   string
	CardHolderName string
}

// Details is a valid form in normalized form.
type Details struct {
	PAN            string
	ExpiryMonth    int
	ExpiryYear     int
	SecurityCode   string
	CardHolderName string
}

// Validate checks the format of every field. Field errors are keyed by the JSON field name, so the page
// can show each message under its input. An empty map means the form is valid.
func Validate(form Form, now time.Time) (Details, map[string]string) {
	fieldErrors := map[string]string{}
	details := Details{SecurityCode: form.SecurityCode}

	pan := strings.NewReplacer(" ", "", "-", "").Replace(form.PAN)
	if !isDigits(pan) || len(pan) < 13 || len(pan) > 19 || !PassesLuhn(pan) {
		fieldErrors["pan"] = "Card number is not valid."
	} else if DetectBrand(pan) == "" {
		fieldErrors["pan"] = "This card type is not accepted."
	}
	details.PAN = pan

	month, year, valid := parseExpiryDate(form.ExpiryDate)
	if !valid {
		fieldErrors["expiryDate"] = "Expiry date must be in MM/YY format."
	} else if IsExpired(month, year, now) {
		fieldErrors["expiryDate"] = "This card has expired."
	}
	details.ExpiryMonth = month
	details.ExpiryYear = year

	if !securityCodePattern.MatchString(form.SecurityCode) {
		fieldErrors["securityCode"] = "Security code must have 3 digits."
	}

	holderName, valid := NormalizeHolderName(form.CardHolderName)
	if !valid {
		fieldErrors["cardHolderName"] = "Enter the name as printed on the card."
	}
	details.CardHolderName = holderName

	return details, fieldErrors
}

// PassesLuhn checks the Luhn checksum: from the right, every second digit is doubled
// (minus 9 if it is above 9), and the sum of all digits must be divisible by 10.
func PassesLuhn(digits string) bool {
	sum := 0
	double := false
	for index := len(digits) - 1; index >= 0; index-- {
		digit := int(digits[index] - '0')
		if double {
			digit = digit * 2
			if digit > 9 {
				digit = digit - 9
			}
		}
		sum += digit
		double = !double
	}
	return sum%10 == 0
}

// DetectBrand returns the brand from the first digits of the PAN, or "" if the bank does not accept it.
func DetectBrand(pan string) string {
	if strings.HasPrefix(pan, "9891") {
		return BrandDinaCard
	}
	if strings.HasPrefix(pan, "4") {
		return BrandVisa
	}
	if len(pan) >= 4 {
		firstTwo, _ := strconv.Atoi(pan[:2])
		firstFour, _ := strconv.Atoi(pan[:4])
		if (firstTwo >= 51 && firstTwo <= 55) || (firstFour >= 2221 && firstFour <= 2720) {
			return BrandMastercard
		}
	}
	return ""
}

func parseExpiryDate(expiryDate string) (int, int, bool) {
	match := expiryDatePattern.FindStringSubmatch(strings.TrimSpace(expiryDate))
	if match == nil {
		return 0, 0, false
	}
	month, _ := strconv.Atoi(match[1])
	shortYear, _ := strconv.Atoi(match[2])
	if month < 1 || month > 12 {
		return 0, 0, false
	}
	return month, 2000 + shortYear, true
}

// IsExpired reports whether a card valid through month/year has expired. A card is valid until the end of its month.
func IsExpired(month int, year int, now time.Time) bool {
	firstDayAfterExpiry := time.Date(year, time.Month(month)+1, 1, 0, 0, 0, 0, time.UTC)
	return !now.UTC().Before(firstDayAfterExpiry)
}

// NormalizeHolderName uppercases the name and collapses spaces, as names are printed on cards.
func NormalizeHolderName(name string) (string, bool) {
	normalized := strings.ToUpper(strings.Join(strings.Fields(name), " "))
	length := len([]rune(normalized))
	if length < 2 || length > 26 {
		return normalized, false
	}
	for _, character := range normalized {
		if !unicode.IsLetter(character) && character != ' ' && character != '\'' && character != '.' && character != '-' {
			return normalized, false
		}
	}
	return normalized, true
}

func isDigits(value string) bool {
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return value != ""
}

// HashPAN returns a keyed hash of the PAN (PCI DSS 3.5.1.1). A plain hash is not enough, because card numbers
// have few possible values and could be found by trying them all. The bank looks cards up by this hash.
func HashPAN(key string, pan string) string {
	return keyedHash(key, "pan:"+pan)
}

// SecurityCode derives the 3-digit security code (CVV2) of a card. Real issuers do the same: the code is computed
// from the PAN and expiry date with the bank's secret card verification key (3DES in an HSM), so it is never stored.
// This is a simplified version of that algorithm, with HMAC-SHA256 instead of 3DES.
func SecurityCode(key string, pan string, expiryMonth int, expiryYear int) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(fmt.Sprintf("security-code:%s:%02d%02d", pan, expiryMonth, expiryYear%100)))
	number := binary.BigEndian.Uint32(mac.Sum(nil)[:4]) % 1000
	return fmt.Sprintf("%03d", number)
}

// SecurityCodeMatches derives the code again and compares in constant time, so the response time does not reveal it.
func SecurityCodeMatches(key string, pan string, expiryMonth int, expiryYear int, securityCode string) bool {
	return hmac.Equal([]byte(SecurityCode(key, pan, expiryMonth, expiryYear)), []byte(securityCode))
}

func keyedHash(key string, value string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

// BIN returns the first digits shown in a masked PAN: 8 digits for 16+ digit PANs, otherwise 6 (PCI DSS 3.4.1).
func BIN(pan string) string {
	if len(pan) >= 16 {
		return pan[:8]
	}
	return pan[:6]
}

func LastFour(pan string) string {
	return pan[len(pan)-4:]
}

// Mask shows at most the BIN and the last four digits (PCI DSS 3.4.1).
func Mask(bin string, lastFour string) string {
	return bin + "******" + lastFour
}
