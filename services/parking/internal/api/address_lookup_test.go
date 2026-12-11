package api

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDistanceToGeometryMeters(t *testing.T) {
	target := mapPoint{Latitude: 45.2551, Longitude: 19.8452}

	// A street running east–west about 50 m north of the target.
	line := `{"type":"MultiLineString","coordinates":[[[19.8440,45.25555],[19.8465,45.25555]]]}`
	distance, err := distanceToGeometryMeters(target, line)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(distance-50) > 2 {
		t.Fatalf("line distance = %.1f, want about 50", distance)
	}

	point := `{"type":"Point","coordinates":[19.8452,45.2551]}`
	distance, err = distanceToGeometryMeters(target, point)
	if err != nil {
		t.Fatal(err)
	}
	if distance > 0.01 {
		t.Fatalf("point distance = %.3f, want 0", distance)
	}

	if _, err := distanceToGeometryMeters(target, `{"type":"Polygon","coordinates":[]}`); err == nil {
		t.Fatal("expected an error for an unsupported geometry")
	}
}

func TestDistanceToSegmentUsesSegmentEnd(t *testing.T) {
	target := mapPoint{Latitude: 45.2551, Longitude: 19.8452}
	start := mapPoint{Latitude: 45.2551, Longitude: 19.8460}
	end := mapPoint{Latitude: 45.2551, Longitude: 19.8470}

	distance := distanceToSegmentMeters(target, start, end)
	if math.Abs(distance-distanceMeters(target, start)) > 0.01 {
		t.Fatalf("distance = %.2f, want the distance to the nearest end", distance)
	}
}

func TestNominatimGeocoderReturnsAndCachesAddress(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		query := r.URL.Query()
		if r.URL.Path != "/search" || query.Get("q") != "Dunavska 12, Novi Sad" || query.Get("bounded") != "1" || r.Header.Get("User-Agent") == "" {
			t.Fatalf("unexpected geocoder request: %s", r.URL.String())
		}
		_, _ = w.Write([]byte(`[{"lat":"45.2563","lon":"19.8489","display_name":"12, Dunavska, Novi Sad"}]`))
	}))
	defer server.Close()

	geocoder := NewNominatimGeocoder(server.URL)
	for range 2 {
		address, err := geocoder.GeocodeAddress("Dunavska 12")
		if err != nil {
			t.Fatal(err)
		}
		if address.Point.Latitude != 45.2563 || address.Point.Longitude != 19.8489 || address.DisplayName == "" {
			t.Fatalf("unexpected address: %#v", address)
		}
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1 because the second lookup is cached", requests)
	}
}

func TestNominatimGeocoderReportsMissingAddress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()

	_, err := NewNominatimGeocoder(server.URL).GeocodeAddress("Nepostojeća 1")
	if !errors.Is(err, errAddressNotFound) {
		t.Fatalf("error = %v, want errAddressNotFound", err)
	}
}
