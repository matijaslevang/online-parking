package database

import (
	"encoding/json"
	"testing"
	"time"

	"parking/internal/domain"
)

func TestOfficialLocations(t *testing.T) {
	locations, err := officialLocations()
	if err != nil {
		t.Fatal(err)
	}
	if len(locations) < 200 {
		t.Fatalf("locations = %d, want the full official list", len(locations))
	}

	names := map[string]bool{}
	zones := map[string]int{}
	for _, location := range locations {
		if location.Name == "" || names[location.Name] {
			t.Fatalf("missing or duplicate location name %q", location.Name)
		}
		names[location.Name] = true
		zones[location.ZoneType]++

		if location.Street == "" || !location.Active {
			t.Fatalf("%s is missing the street", location.Name)
		}
		if location.Geometry == "" {
			t.Fatalf("%s has no map geometry", location.Name)
		}
		var geometry struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal([]byte(location.Geometry), &geometry); err != nil || (geometry.Type != "MultiLineString" && geometry.Type != "Point") {
			t.Fatalf("%s has invalid geometry %q", location.Name, location.Geometry)
		}
		if location.MinDurationMinutes <= 0 || location.MinDurationMinutes > location.MaxDurationMinutes || location.MaxDurationMinutes > location.MaxTotalDurationMinutes {
			t.Fatalf("%s duration bounds are inconsistent", location.Name)
		}
		if location.ExtensionAllowed != (location.MaxExtensionCount > 0) {
			t.Fatalf("%s extension policy is inconsistent", location.Name)
		}
		if len(location.RateBands) != 1 || location.RateBands[0].StartMinute != location.ChargingStartMinute || location.RateBands[0].EndMinute != location.ChargingEndMinute {
			t.Fatalf("%s rate band does not cover the charging window", location.Name)
		}
	}
	for _, zone := range []string{"EXTRA", "RED", "BLUE", "WHITE"} {
		if zones[zone] == 0 {
			t.Fatalf("zone %s has no sections", zone)
		}
	}
}

func TestOfficialLocationsCanBePurchasedDuringChargingHours(t *testing.T) {
	locations, err := officialLocations()
	if err != nil {
		t.Fatal(err)
	}
	startsAt := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	for _, location := range locations {
		if _, err := domain.ValidateAndPrice(location, location.MaxDurationMinutes, startsAt); err != nil {
			t.Fatalf("%s is not purchasable: %v", location.Name, err)
		}
	}
}
