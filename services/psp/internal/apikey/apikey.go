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
