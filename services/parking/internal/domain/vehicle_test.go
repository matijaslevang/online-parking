package domain

import "testing"

func TestNormalizeLicencePlate(t *testing.T) {
	tests := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{raw: " bg-123-aa ", want: "BG123AA"},
		{raw: "BG 123 AA", want: "BG123AA"},
		{raw: "AB12", want: "AB12"},
		{raw: "ABCD123456", want: "ABCD123456"},
		{raw: "AB1", wantErr: true},
		{raw: "ABCD1234567", wantErr: true},
		{raw: "BG 123 AA!", wantErr: true},
		{raw: "", wantErr: true},
	}

	for _, test := range tests {
		got, err := NormalizeLicencePlate(test.raw)
		if test.wantErr {
			if err == nil {
				t.Fatalf("NormalizeLicencePlate(%q) expected an error", test.raw)
			}
			continue
		}
		if err != nil {
			t.Fatalf("NormalizeLicencePlate(%q) unexpected error: %v", test.raw, err)
		}
		if got != test.want {
			t.Fatalf("NormalizeLicencePlate(%q) = %q, want %q", test.raw, got, test.want)
		}
	}
}

func TestNormalizeLabel(t *testing.T) {
	got, err := NormalizeLabel("  home car  ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "home car" {
		t.Fatalf("got %q", got)
	}

	if _, err := NormalizeLabel(""); err != nil {
		t.Fatal(err)
	}

	longLabel := ""
	for range maxVehicleLabelLength + 1 {
		longLabel += "a"
	}
	if _, err := NormalizeLabel(longLabel); err == nil {
		t.Fatal("expected label length error")
	}
}
