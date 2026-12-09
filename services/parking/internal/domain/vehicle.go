package domain

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

const maxVehicleLabelLength = 40

var (
	ErrInvalidLicencePlate = errors.New("invalid licence plate")
	ErrInvalidLabel        = errors.New("invalid vehicle label")
	licencePlatePattern    = regexp.MustCompile(`^[A-Z0-9]{4,10}$`)
)

func NormalizeLicencePlate(raw string) (string, error) {
	plate := strings.ToUpper(strings.TrimSpace(raw))
	plate = strings.ReplaceAll(plate, " ", "")
	plate = strings.ReplaceAll(plate, "-", "")
	if !licencePlatePattern.MatchString(plate) {
		return "", ErrInvalidLicencePlate
	}
	return plate, nil
}

func NormalizeLabel(raw string) (string, error) {
	label := strings.TrimSpace(raw)
	if utf8.RuneCountInString(label) > maxVehicleLabelLength {
		return "", ErrInvalidLabel
	}
	return label, nil
}
