package domain

import (
	"testing"
	"time"

	"parking/internal/models"
)

func TestValidateAndPriceUsesLocalRateBand(t *testing.T) {
	zone := models.ParkingLocation{TimeZone: "Europe/Belgrade", Currency: "RSD", MinDurationMinutes: 30, MaxDurationMinutes: 120, ChargingStartMinute: 7 * 60, ChargingEndMinute: 21 * 60, RateBands: []models.RateBand{{StartMinute: 7 * 60, EndMinute: 19 * 60, UnitMinutes: 60, AmountMinor: 12000, Currency: "RSD"}, {StartMinute: 19 * 60, EndMinute: 21 * 60, UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"}}}
	start := time.Date(2026, 6, 1, 18, 30, 0, 0, time.FixedZone("CEST", 2*60*60))
	amount, err := ValidateAndPrice(zone, 60, start.UTC())
	if err != nil {
		t.Fatal(err)
	}
	if amount != 9000 {
		t.Fatalf("amount = %d, want 9000", amount)
	}
}

func TestValidateAndPriceRejectsOutsideChargingHours(t *testing.T) {
	zone := models.ParkingLocation{TimeZone: "UTC", Currency: "RSD", MinDurationMinutes: 30, MaxDurationMinutes: 60, ChargingStartMinute: 8 * 60, ChargingEndMinute: 9 * 60, RateBands: []models.RateBand{{StartMinute: 8 * 60, EndMinute: 9 * 60, UnitMinutes: 60, AmountMinor: 6000, Currency: "RSD"}}}
	_, err := ValidateAndPrice(zone, 30, time.Date(2026, 6, 1, 8, 45, 0, 0, time.UTC))
	if err != ErrOutsideCharging {
		t.Fatalf("error = %v, want %v", err, ErrOutsideCharging)
	}
}
