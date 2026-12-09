package database

import (
	"testing"
	"time"

	"parking/internal/domain"
)

func TestDefaultLocations(t *testing.T) {
	locations := defaultLocations()
	if len(locations) != 10 {
		t.Fatalf("locations = %d, want 10", len(locations))
	}

	names := map[string]bool{}
	wantedStreets := map[string]bool{
		"Bulevar cara Lazara":      false,
		"Bulevar Evrope":           false,
		"Bulevar patrijarha Pavla": false,
		"Narodnog fronta":          false,
		"Beogradski kej":           false,
		"Zmaj Jovina":              false,
		"Kralja Aleksandra":        false,
		"Bulevar oslobođenja":      false,
		"Miše Dimitrijevića":       false,
		"Ilije Ognjanovića":        false,
	}
	for _, location := range locations {
		if location.Name == "" || names[location.Name] {
			t.Fatalf("missing or duplicate location name %q", location.Name)
		}
		names[location.Name] = true

		if location.Street == "" || location.StreetFrom == "" || location.StreetTo == "" || location.Description == "" || !location.Active {
			t.Fatalf("%s is missing street-range display details", location.Name)
		}
		if location.ZoneType != "WHITE" && location.ZoneType != "BLUE" && location.ZoneType != "RED" && location.ZoneType != "EXTRA" {
			t.Fatalf("%s has invalid zone type %q", location.Name, location.ZoneType)
		}
		if location.SourceDocument == "" {
			t.Fatalf("%s is missing source metadata", location.Name)
		}
		if _, err := time.LoadLocation(location.TimeZone); err != nil {
			t.Fatalf("%s time zone: %v", location.Name, err)
		}
		if len(location.Currency) != 3 {
			t.Fatalf("%s currency %q", location.Name, location.Currency)
		}
		if location.MinDurationMinutes <= 0 || location.MinDurationMinutes > location.MaxDurationMinutes || location.MaxDurationMinutes > location.MaxTotalDurationMinutes {
			t.Fatalf("%s duration bounds are inconsistent", location.Name)
		}
		if location.ExtensionAllowed != (location.MaxExtensionCount > 0) {
			t.Fatalf("%s extension policy is inconsistent", location.Name)
		}
		if location.ChargingStartMinute < 0 || location.ChargingEndMinute > 24*60 || location.ChargingStartMinute >= location.ChargingEndMinute {
			t.Fatalf("%s charging window is invalid", location.Name)
		}
		if _, found := wantedStreets[location.Street]; !found {
			t.Fatalf("unexpected sample street %q", location.Street)
		}
		wantedStreets[location.Street] = true

		coveredUntil := location.ChargingStartMinute
		for _, band := range location.RateBands {
			if band.Currency != location.Currency || band.AmountMinor <= 0 || band.UnitMinutes <= 0 {
				t.Fatalf("%s has an invalid rate band", location.Name)
			}
			if band.AmountMinor%int64(band.UnitMinutes) != 0 {
				t.Fatalf("%s rate must be divisible into whole minor units per minute", location.Name)
			}
			if band.StartMinute != coveredUntil || band.EndMinute <= band.StartMinute || band.EndMinute > location.ChargingEndMinute {
				t.Fatalf("%s rate bands must cover the charging window without gaps", location.Name)
			}
			coveredUntil = band.EndMinute
		}
		if coveredUntil != location.ChargingEndMinute {
			t.Fatalf("%s rate bands do not cover the charging window", location.Name)
		}
	}
	for street, found := range wantedStreets {
		if !found {
			t.Fatalf("sample street %q is missing", street)
		}
	}
}

func TestDefaultLocationsCanBePurchasedDuringChargingHours(t *testing.T) {
	startsAt := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	for _, location := range defaultLocations() {
		if _, err := domain.ValidateAndPrice(location, location.MinDurationMinutes, startsAt); err != nil {
			t.Fatalf("%s is not purchasable: %v", location.Name, err)
		}
	}
}
