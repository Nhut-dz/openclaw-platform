package auth

// TODO: Replace with bcrypt (golang.org/x/crypto/bcrypt) for production.
// This implementation uses SHA-256 with a random salt, which is not as
// resistant to brute-force attacks as bcrypt/scrypt/argon2.

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

const saltLength = 16

// HashPassword generates a salted SHA-256 hash of the password.
// The returned string has the format "salt:hash" (hex encoded).
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	hash := computeHash(password, salt)
	return hex.EncodeToString(salt) + ":" + hex.EncodeToString(hash), nil
}

// CheckPassword verifies a password against a "salt:hash" string.
func CheckPassword(password, encoded string) bool {
	parts := strings.SplitN(encoded, ":", 2)
	if len(parts) != 2 {
		return false
	}

	salt, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}

	expectedHash, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}

	actualHash := computeHash(password, salt)
	return subtle.ConstantTimeCompare(expectedHash, actualHash) == 1
}

// computeHash produces a SHA-256 digest of salt+password.
func computeHash(password string, salt []byte) []byte {
	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(password))
	return h.Sum(nil)
}
