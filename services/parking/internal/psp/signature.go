package psp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
)

// Callbacks older than this are rejected, so a captured callback cannot be replayed later.
const maxCallbackAge = 5 * time.Minute

var ErrInvalidSignature = errors.New("invalid callback signature")

// VerifySignature checks the X-PSP-Signature header: HMAC-SHA256 (hex) of timestamp + "." + body.
func VerifySignature(secret string, timestamp string, body []byte, signature string, now time.Time) error {
	if secret == "" {
		return ErrNotConfigured
	}

	signedAt, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return ErrInvalidSignature
	}
	age := now.Sub(signedAt)
	if age > maxCallbackAge || age < -maxCallbackAge {
		return ErrInvalidSignature
	}

	received, err := hex.DecodeString(signature)
	if err != nil {
		return ErrInvalidSignature
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	if !hmac.Equal(received, mac.Sum(nil)) {
		return ErrInvalidSignature
	}
	return nil
}
