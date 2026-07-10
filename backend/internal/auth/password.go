// Package auth provides password hashing (PBKDF2-HMAC-SHA256, implemented
// with the Go standard library only) and JWT issuance/verification.
//
// Note: this project intentionally avoids golang.org/x/crypto because that
// module cannot be fetched in network-restricted build environments (its
// vanity import path resolves through golang.org, which may be blocked).
// PBKDF2-HMAC-SHA256 with a high iteration count is a solid, well-reviewed
// construction and is what this implementation uses.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const (
	pbkdf2Iterations = 210_000
	saltBytes        = 16
	keyBytes         = 32
)

// pbkdf2 derives a key of length dkLen from password+salt using
// HMAC-SHA256 as the pseudorandom function (RFC 8018).
func pbkdf2(password, salt []byte, iterations, dkLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (dkLen + hashLen - 1) / hashLen
	var derived []byte

	for block := 1; block <= numBlocks; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		result := make([]byte, len(u))
		copy(result, u)

		for i := 1; i < iterations; i++ {
			mac.Reset()
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range result {
				result[j] ^= u[j]
			}
		}
		derived = append(derived, result...)
	}

	return derived[:dkLen]
}

// HashPassword returns an encoded string containing the algorithm
// parameters, salt, and derived key, e.g.:
//
//	pbkdf2-sha256$210000$<base64 salt>$<base64 hash>
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generating salt: %w", err)
	}

	hash := pbkdf2([]byte(password), salt, pbkdf2Iterations, keyBytes)

	encoded := fmt.Sprintf("pbkdf2-sha256$%d$%s$%s",
		pbkdf2Iterations,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)
	return encoded, nil
}

// VerifyPassword checks a plaintext password against a hash produced by
// HashPassword, using a constant-time comparison.
func VerifyPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false, fmt.Errorf("invalid hash format")
	}

	iterations, err := strconv.Atoi(parts[1])
	if err != nil {
		return false, fmt.Errorf("invalid iteration count: %w", err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false, fmt.Errorf("invalid salt encoding: %w", err)
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false, fmt.Errorf("invalid hash encoding: %w", err)
	}

	actualHash := pbkdf2([]byte(password), salt, iterations, len(expectedHash))
	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
