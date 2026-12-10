package signature

import (
	"testing"
	"time"
)

func TestVerify(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	timestamp := now.Add(-time.Minute).Format(time.RFC3339)
	oldTimestamp := now.Add(-10 * time.Minute).Format(time.RFC3339)
	body := []byte(`{"merchantId":"PARKING-NS","amount":"12.50"}`)

	if err := Verify("secret", timestamp, body, Sign("secret", timestamp, body), now); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}

	cases := map[string]struct {
		timestamp string
		body      []byte
		signature string
	}{
		"wrong secret":      {timestamp, body, Sign("other", timestamp, body)},
		"changed body":      {timestamp, []byte(`{"merchantId":"PARKING-NS","amount":"1.00"}`), Sign("secret", timestamp, body)},
		"old timestamp":     {oldTimestamp, body, Sign("secret", oldTimestamp, body)},
		"invalid timestamp": {"yesterday", body, Sign("secret", "yesterday", body)},
		"not hex":           {timestamp, body, "not-hex"},
	}
	for name, testCase := range cases {
		if err := Verify("secret", testCase.timestamp, testCase.body, testCase.signature, now); err != ErrInvalid {
			t.Errorf("%s: got %v, expected ErrInvalid", name, err)
		}
	}
}
