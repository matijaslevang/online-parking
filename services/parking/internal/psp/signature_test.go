package psp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"
)

func sign(secret string, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySignature(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	timestamp := now.Add(-time.Minute).Format(time.RFC3339)
	body := []byte(`{"merchantOrderId":"abc","status":"SUCCESS"}`)
	validSignature := sign("whsec_test", timestamp, body)

	if err := VerifySignature("whsec_test", timestamp, body, validSignature, now); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}

	cases := map[string]struct {
		secret    string
		timestamp string
		body      []byte
		signature string
		expected  error
	}{
		"wrong secret":      {"whsec_other", timestamp, body, validSignature, ErrInvalidSignature},
		"changed body":      {"whsec_test", timestamp, []byte(`{"merchantOrderId":"abc","status":"FAILED"}`), validSignature, ErrInvalidSignature},
		"old timestamp":     {"whsec_test", now.Add(-10 * time.Minute).Format(time.RFC3339), body, sign("whsec_test", now.Add(-10*time.Minute).Format(time.RFC3339), body), ErrInvalidSignature},
		"invalid timestamp": {"whsec_test", "yesterday", body, validSignature, ErrInvalidSignature},
		"not hex":           {"whsec_test", timestamp, body, "not-hex", ErrInvalidSignature},
		"missing secret":    {"", timestamp, body, validSignature, ErrNotConfigured},
	}
	for name, testCase := range cases {
		err := VerifySignature(testCase.secret, testCase.timestamp, testCase.body, testCase.signature, now)
		if !errors.Is(err, testCase.expected) {
			t.Errorf("%s: got %v, expected %v", name, err, testCase.expected)
		}
	}
}
