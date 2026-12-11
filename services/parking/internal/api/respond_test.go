package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSONRejectsUnexpectedAndTrailingInput(t *testing.T) {
	tests := []struct {
		name string
		body string
		ok   bool
	}{
		{name: "valid", body: `{"name":"Stari Grad"}`, ok: true},
		{name: "unknown field", body: `{"name":"Stari Grad","extra":true}`, ok: false},
		{name: "trailing value", body: `{"name":"Stari Grad"}{}`, ok: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
			response := httptest.NewRecorder()
			var destination struct {
				Name string `json:"name"`
			}

			if got := decodeJSON(response, request, &destination); got != test.ok {
				t.Fatalf("decodeJSON() = %t, want %t", got, test.ok)
			}
			if !test.ok && response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestStreetRangeWithoutCrossStreets(t *testing.T) {
	if got := streetRange("Dunavska", "", ""); got != "Dunavska" {
		t.Fatalf("streetRange = %q, want the street only", got)
	}
	if got := streetRange("Sutjeska", "Maksima Gorkog", "Radnička"); got != "Sutjeska, Maksima Gorkog – Radnička" {
		t.Fatalf("streetRange = %q", got)
	}
}
