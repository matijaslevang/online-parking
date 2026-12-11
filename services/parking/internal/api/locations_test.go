package api

import (
	"testing"

	"parking/internal/models"
)

func TestParkingLocationResponseIncludesStreetRangeAndGeometry(t *testing.T) {
	location := models.ParkingLocation{
		ID:             7,
		Name:           "Zmaj Jovina, Dunavska – Modene",
		Street:         "Zmaj Jovina",
		StreetFrom:     "Dunavska",
		StreetTo:       "Modene",
		ZoneType:       "EXTRA",
		SourceDocument: "Službeni list Grada Novog Sada 2/2026",
		Verified:       true,
		LotCodes:       "783,784",
		Geometry:       `{"type":"Point","coordinates":[19.8452,45.2551]}`,
	}

	response := toParkingLocationResponse(location)

	if response.ID != location.ID || response.Street != location.Street || response.StreetFrom != location.StreetFrom || response.StreetTo != location.StreetTo {
		t.Fatalf("street range was not mapped: %#v", response)
	}
	if response.ZoneType != "EXTRA" || response.SourceDocument != location.SourceDocument || !response.Verified {
		t.Fatalf("source metadata was not mapped: %#v", response)
	}
	if len(response.LotCodes) != 2 || response.LotCodes[1] != "784" || string(response.Geometry) != location.Geometry {
		t.Fatalf("lot codes or geometry were not mapped: %#v", response)
	}
}

func TestParkingLocationResponseWithoutGeometry(t *testing.T) {
	response := toParkingLocationResponse(models.ParkingLocation{Name: "Unknown"})
	if string(response.Geometry) != "null" || len(response.LotCodes) != 0 {
		t.Fatalf("empty geometry and lot codes were not mapped: %#v", response)
	}
}
