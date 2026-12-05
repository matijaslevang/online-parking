package apikey

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

type Generated struct {
	FullKey string
	Prefix  string
	Hash    string
}

// The prefix is stored in plain text to find the key. The full key is shown once and only its hash is stored.
func Generate() Generated {
	prefix := "psk_" + strings.ToLower(rand.Text())[:8]
	secret := strings.ToLower(rand.Text())
	fullKey := prefix + "_" + secret
	return Generated{FullKey: fullKey, Prefix: prefix, Hash: Hash(fullKey)}
}

func Hash(fullKey string) string {
	sum := sha256.Sum256([]byte(fullKey))
	return hex.EncodeToString(sum[:])
}

// Prefix extracts the lookup prefix from a full key (psk_<8>_<secret>). The second value is false if the format is wrong.
func Prefix(fullKey string) (string, bool) {
	parts := strings.Split(fullKey, "_")
	if len(parts) != 3 || parts[0] != "psk" {
		return "", false
	}
	return parts[0] + "_" + parts[1], true
}
