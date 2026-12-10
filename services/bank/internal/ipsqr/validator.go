package ipsqr

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Rules follow the NBS IPS QR standard for type PR and were checked against the official NBS validator
// (https://nbs.rs/QRcode/api/qr/v1/validate). Like NBS, the tag order is not enforced.
var (
	accountPattern     = regexp.MustCompile(`^\d{18}$`)
	amountPattern      = regexp.MustCompile(`^RSD(\d{1,15}),(\d{0,2})$`)
	paymentCodePattern = regexp.MustCompile(`^[12]\d{2}$`)
	referencePattern   = regexp.MustCompile(`^(\d{2})([0-9A-Za-z-]{1,23})$`)
)

var requiredTags = []string{"K", "V", "C", "R", "N", "I", "SF"}

var allowedTags = map[string]bool{
	"K": true, "V": true, "C": true, "R": true, "N": true, "I": true,
	"P": true, "SF": true, "S": true, "RO": true,
}

// Validate parses an IPS QR text and checks every tag. The error message says which tag is wrong.
func Validate(text string) (Payment, error) {
	tags := map[string]string{}
	for _, part := range strings.Split(text, "|") {
		name, value, found := strings.Cut(part, ":")
		if !found || name == "" {
			return Payment{}, fmt.Errorf("invalid part %q, expected TAG:value", part)
		}
		if !allowedTags[name] {
			return Payment{}, fmt.Errorf("unknown tag %s", name)
		}
		if _, repeated := tags[name]; repeated {
			return Payment{}, fmt.Errorf("tag %s appears more than once", name)
		}
		tags[name] = value
	}
	for _, name := range requiredTags {
		if _, present := tags[name]; !present {
			return Payment{}, fmt.Errorf("required tag %s is missing", name)
		}
	}

	if tags["K"] != "PR" {
		return Payment{}, fmt.Errorf("tag K must be PR (payment at a point of sale)")
	}
	if tags["V"] != "01" {
		return Payment{}, fmt.Errorf("tag V must be 01")
	}
	if tags["C"] != "1" {
		return Payment{}, fmt.Errorf("tag C must be 1 (UTF-8)")
	}
	if !accountPattern.MatchString(tags["R"]) || !hasValidControlDigits(tags["R"]) {
		return Payment{}, fmt.Errorf("tag R must be an 18-digit account number with valid control digits")
	}
	nameLength := utf8.RuneCountInString(tags["N"])
	if nameLength < 1 || nameLength > 70 {
		return Payment{}, fmt.Errorf("tag N must have 1 to 70 characters")
	}
	amountRSDMinor, err := parseAmount(tags["I"])
	if err != nil {
		return Payment{}, err
	}
	if utf8.RuneCountInString(tags["P"]) > 70 {
		return Payment{}, fmt.Errorf("tag P must have at most 70 characters")
	}
	if !paymentCodePattern.MatchString(tags["SF"]) {
		return Payment{}, fmt.Errorf("tag SF must be 3 digits starting with 1 or 2")
	}
	if utf8.RuneCountInString(tags["S"]) > 35 {
		return Payment{}, fmt.Errorf("tag S must have at most 35 characters")
	}
	if reference, present := tags["RO"]; present {
		if err := validateReference(reference); err != nil {
			return Payment{}, err
		}
	}

	return Payment{
		AccountNumber:  tags["R"],
		RecipientName:  tags["N"],
		AmountRSDMinor: amountRSDMinor,
		PaymentCode:    tags["SF"],
		Purpose:        tags["S"],
		Reference:      tags["RO"],
	}, nil
}

// parseAmount reads "RSD150,5" as 15050 minor units. The decimal comma is required.
func parseAmount(value string) (int64, error) {
	match := amountPattern.FindStringSubmatch(value)
	if match == nil {
		return 0, fmt.Errorf("tag I must be RSD followed by the amount with a decimal comma, for example RSD150,00")
	}
	whole, _ := strconv.ParseInt(match[1], 10, 64)
	fraction := match[2]
	for len(fraction) < 2 {
		fraction += "0"
	}
	cents, _ := strconv.ParseInt(fraction, 10, 64)
	amountMinor := whole*100 + cents
	if amountMinor <= 0 {
		return 0, fmt.Errorf("tag I must be a positive amount")
	}
	return amountMinor, nil
}

// validateReference checks RO: a 2-digit model and the reference number. Model 97 has control digits.
func validateReference(value string) error {
	match := referencePattern.FindStringSubmatch(value)
	if match == nil {
		return fmt.Errorf("tag RO must be a 2-digit model followed by a reference of at most 23 characters")
	}
	if match[1] == "97" {
		digits := strings.ReplaceAll(match[2], "-", "")
		if len(digits) < 3 || !isDigits(digits) {
			return fmt.Errorf("tag RO with model 97 must contain control digits and a number")
		}
		// Model 97: the first two digits are the control digits of the rest of the number.
		if !hasValidControlDigits(digits[2:] + digits[:2]) {
			return fmt.Errorf("tag RO does not have valid model 97 control digits")
		}
	}
	return nil
}

// hasValidControlDigits implements the ISO 7064 MOD 97-10 check: the whole number modulo 97 must be 1.
// Serbian account numbers use it with the last two digits as control digits.
func hasValidControlDigits(digits string) bool {
	remainder := 0
	for _, digit := range digits {
		remainder = (remainder*10 + int(digit-'0')) % 97
	}
	return remainder == 1
}

func isDigits(value string) bool {
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return value != ""
}
