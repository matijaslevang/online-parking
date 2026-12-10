package signature

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
)

// Requests older than this are rejected, so a captured request cannot be replayed later.
const maxRequestAge = 5 * time.Minute

var ErrInvalid = errors.New("invalid signature")

// Sign returns the HMAC-SHA256 (hex) of timestamp + "." + body. The PSP signs its requests the same way.
func Sign(secret string, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify checks the signature and that the RFC 3339 timestamp is recent.
func Verify(secret string, timestamp string, body []byte, signature string, now time.Time) error {
	signedAt, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return ErrInvalid
	}
	age := now.Sub(signedAt)
	if age > maxRequestAge || age < -maxRequestAge {
		return ErrInvalid
	}

	received, err := hex.DecodeString(signature)
	if err != nil {
		return ErrInvalid
	}
	expected, _ := hex.DecodeString(Sign(secret, timestamp, body))
	if !hmac.Equal(received, expected) {
		return ErrInvalid
	}
	return nil
}
