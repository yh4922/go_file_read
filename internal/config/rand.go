package config

import (
	"crypto/rand"
	"encoding/hex"
)

// randomToken returns n bytes of cryptographically strong random data as hex.
func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
