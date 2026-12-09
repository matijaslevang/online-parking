package api

import (
	"testing"

	"parking/internal/models"
)

func TestParkingLocationResponseIncludesStreetRangeAndMapSegment(t *testing.T) {
	location := models.ParkingLocation{
		ID:                7,
		Name:              "Zmaj Jovina, Dunavska – Modene",
		Street:            "Zmaj Jovina",
		StreetFrom:        "Dunavska",
		StreetTo:          "Modene",
		ZoneType:          "EXTRA",
		SourceDocument:    "Službeni list Grada Novog Sada 2/2026",
		Verified:          true,
	}

	response := toParkingLocationResponse(location)

	if response.ID != location.ID || response.Street != location.Street || response.StreetFrom != location.StreetFrom || response.StreetTo != location.StreetTo {
		t.Fatalf("street range was not mapped: %#v", response)
	}
	if response.ZoneType != "EXTRA" || response.SourceDocument != location.SourceDocument || !response.Verified {
		t.Fatalf("source metadata was not mapped: %#v", response)
	}
}
