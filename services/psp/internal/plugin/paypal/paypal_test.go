package paypal

import (
	"testing"

	"psp/internal/plugin"
)

func TestCheckCapture(t *testing.T) {
	completed := func(value string, currency string) capture {
		charged := capture{ID: "C1", Status: "COMPLETED"}
		charged.Amount.Value = value
		charged.Amount.CurrencyCode = currency
		return charged
	}

	cases := map[string]struct {
		charged  capture
		expected string
	}{
		"same amount":       {completed("10.00", "EUR"), plugin.AttemptSuccess},
		"same value":        {completed("10", "EUR"), plugin.AttemptSuccess},
		"other amount":      {completed("1.00", "EUR"), plugin.AttemptFailed},
		"other currency":    {completed("10.00", "USD"), plugin.AttemptFailed},
		"declined":          {capture{ID: "C1", Status: "DECLINED"}, plugin.AttemptFailed},
		"not final capture": {capture{ID: "C1", Status: "PENDING"}, plugin.AttemptPending},
	}
	for name, testCase := range cases {
		result := checkCapture(testCase.charged, "10.00", "EUR")
		if result.Status != testCase.expected {
			t.Errorf("%s: got %s, expected %s", name, result.Status, testCase.expected)
		}
	}
}
