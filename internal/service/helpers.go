package service

import (
	"crypto/rand"
	"math/big"
)

// generateRandomCode produces a cryptographically random string with the given
// prefix, character alphabet, and random body length.
func generateRandomCode(prefix, charset string, length int) string {
	b := make([]byte, length)
	max := big.NewInt(int64(len(charset)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			b[i] = charset[i%len(charset)]
			continue
		}
		b[i] = charset[n.Int64()]
	}
	return prefix + string(b)
}
