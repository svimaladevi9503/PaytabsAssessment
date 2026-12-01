package services

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// HashPIN computes the hexadecimal SHA-256 hash of a plaintext PIN.
func HashPIN(pin string) string {
	sum := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(sum[:])
}

// VerifyPIN hashes the incoming plaintext PIN and compares it against the stored SHA-256 hex digest.
func VerifyPIN(rawPIN, expectedHash string) bool {
	if rawPIN == "" || expectedHash == "" {
		return false
	}
	actualHash := HashPIN(rawPIN)
	return subtle.ConstantTimeCompare([]byte(actualHash), []byte(expectedHash)) == 1
}
