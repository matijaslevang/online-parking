package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNominatimGeocoderReturnsAndCachesStreetRange(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path != "/search" || r.URL.Query().Get("format") != "jsonv2" || r.URL.Query().Get("polygon_geojson") != "1" || r.Header.Get("User-Agent") == "" {
			t.Fatalf("unexpected geocoder request: %s", r.URL.String())
		}
		switch r.URL.Query().Get("q") {
		case "Sutjeska, Novi Sad, Serbia":
			_, _ = w.Write([]byte(`[{"geojson":{"type":"LineString","coordinates":[[19.84,45.25],[19.86,45.25]]}}]`))
		case "Maksima Gorkog, Novi Sad, Serbia":
			_, _ = w.Write([]byte(`[{"geojson":{"type":"LineString","coordinates":[[19.84,45.24],[19.84,45.26]]}}]`))
		case "Radnička, Novi Sad, Serbia":
			_, _ = w.Write([]byte(`[{"geojson":{"type":"LineString","coordinates":[[19.86,45.24],[19.86,45.26]]}}]`))
		default:
			t.Fatalf("unexpected street query: %q", r.URL.Query().Get("q"))
		}
	}))
	defer server.Close()

	geocoder := NewNominatimGeocoder(server.URL)
	segment, err := geocoder.GeocodeStreetRange("Sutjeska ulica", "Ulica Maksima Gorkog", "Radnička ulica")
	if err != nil {
		t.Fatalf("GeocodeStreetRange() error = %v", err)
	}
	if segment.Start.Latitude != 45.25 || segment.Start.Longitude != 19.84 || segment.End.Latitude != 45.25 || segment.End.Longitude != 19.86 {
		t.Fatalf("unexpected segment: %#v", segment)
	}
	if _, err := geocoder.GeocodeStreetRange("Sutjeska ulica", "Ulica Maksima Gorkog", "Radnička ulica"); err != nil {
		t.Fatalf("cached GeocodeStreetRange() error = %v", err)
	}
	if requests != 3 {
		t.Fatalf("requests = %d, want 3 after cached lookup", requests)
	}
}

func TestNominatimGeocoderFallsBackToTheMatchedStreetWhenCrossingIsMissing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") == "Missing, Novi Sad, Serbia" {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		_, _ = fmt.Fprint(w, `[{"geojson":{"type":"LineString","coordinates":[[19.84,45.25],[19.86,45.25]]}}]`)
	}))
	defer server.Close()

	segment, err := NewNominatimGeocoder(server.URL).GeocodeStreetRange("Sutjeska ulica", "Missing", "Radnička ulica")
	if err != nil {
		t.Fatalf("GeocodeStreetRange() error = %v", err)
	}
	if segment.Start.Longitude != 19.84 || segment.End.Longitude != 19.86 {
		t.Fatalf("unexpected fallback segment: %#v", segment)
	}
}
