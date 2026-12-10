package api

import "testing"

func TestFormatAmount(t *testing.T) {
	cases := map[int64]string{1: "0.01", 100: "1.00", 1250: "12.50", 123456: "1234.56"}
	for amountMinor, expected := range cases {
		if actual := formatAmount(amountMinor); actual != expected {
			t.Errorf("formatAmount(%d) = %q, expected %q", amountMinor, actual, expected)
		}
	}
}
