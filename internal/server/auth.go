package server

import (
	"crypto/subtle"
)

// constTimeEq compares two strings in constant time.
func constTimeEq(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
