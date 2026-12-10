package bank

import (
	"testing"
	"time"

	"psp/internal/plugin"
)

func TestToStatusResult(t *testing.T) {
	cases := map[string]struct {
		message  StatusMessage
		expected string
	}{
		"success":        {StatusMessage{Status: StatusSuccess, Amount: "150.00", Currency: "RSD", GlobalTransactionID: "G1"}, plugin.AttemptSuccess},
		"other amount":   {StatusMessage{Status: StatusSuccess, Amount: "1.00", Currency: "RSD"}, plugin.AttemptFailed},
		"other currency": {StatusMessage{Status: StatusSuccess, Amount: "150.00", Currency: "EUR"}, plugin.AttemptFailed},
		"failed":         {StatusMessage{Status: StatusFailed}, plugin.AttemptFailed},
		"expired":        {StatusMessage{Status: StatusExpired}, plugin.AttemptExpired},
		"not paid yet":   {StatusMessage{Status: StatusCreated}, plugin.AttemptPending},
		"unknown status": {StatusMessage{Status: "SOMETHING"}, plugin.AttemptPending},
	}
	for name, testCase := range cases {
		result := ToStatusResult(testCase.message, "150.00", "RSD")
		if result.Status != testCase.expected {
			t.Errorf("%s: got %s, expected %s", name, result.Status, testCase.expected)
		}
	}
}

func TestVerifySignature(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	timestamp := now.Format(time.RFC3339)
	body := []byte(`{"paymentId":"1"}`)

	if err := VerifySignature("secret", timestamp, body, sign("secret", timestamp, body), now); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := VerifySignature("secret", timestamp, body, sign("other", timestamp, body), now); err != ErrInvalidSignature {
		t.Errorf("wrong secret accepted")
	}
	oldTimestamp := now.Add(-10 * time.Minute).Format(time.RFC3339)
	if err := VerifySignature("secret", oldTimestamp, body, sign("secret", oldTimestamp, body), now); err != ErrInvalidSignature {
		t.Errorf("old timestamp accepted")
	}
}
