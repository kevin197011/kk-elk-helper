// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package crypto provides shared AES-GCM and password/token helpers for KK backends.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"

	"golang.org/x/crypto/bcrypt"
)

// Encrypt seals plaintext with AES-GCM. key must be a valid AES key length (16/24/32).
// Ciphertext layout: nonce || sealed.
func Encrypt(key []byte, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// Decrypt opens AES-GCM ciphertext produced by Encrypt.
func Decrypt(key []byte, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ct := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ct, nil)
}

// HashToken returns a stable base64url (raw) SHA-256 of secret||pepper.
func HashToken(secret string, pepper []byte) string {
	h := sha256.Sum256(append([]byte(secret), pepper...))
	return base64.RawStdEncoding.EncodeToString(h[:])
}

// HashPassword returns a bcrypt hash of pw (DefaultCost).
func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// CheckPassword reports whether pw matches a bcrypt hash.
// Existing hashes with other costs (e.g. 12) still verify.
func CheckPassword(hash, pw string) bool {
	if hash == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// MaskSecret redacts the middle of a secret for logs/UI.
func MaskSecret(s string) string {
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "..." + s[len(s)-4:]
}

// DeriveKey returns SHA-256(secret) as a 32-byte AES key.
func DeriveKey(secret string) []byte {
	h := sha256.Sum256([]byte(secret))
	return h[:]
}

// SHA256Hex returns the hex-encoded SHA-256 of s.
func SHA256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// HashAPIToken is SHA-256 hex of a raw API token (no pepper).
func HashAPIToken(raw string) string {
	return SHA256Hex(raw)
}

// RandomHex returns hex encoding of nBytes random bytes.
func RandomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// RandomURLSafe returns raw URL-safe base64 of nBytes random bytes.
func RandomURLSafe(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// NewID returns 16 random bytes as hex (32 chars). Errors are swallowed as empty entropy failure is rare.
func NewID() string {
	h, err := RandomHex(16)
	if err != nil {
		return ""
	}
	return h
}

// PrefixedID returns prefix + RandomHex(nBytes). For product ClientID/ClientSecret.
func PrefixedID(prefix string, nBytes int) (string, error) {
	h, err := RandomHex(nBytes)
	if err != nil {
		return "", err
	}
	return prefix + h, nil
}

// EncodeBlob stores binary ciphertext in a UTF-8 text column.
func EncodeBlob(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

// DecodeBlob reads ciphertext from a text column (strict base64).
func DecodeBlob(s string) ([]byte, error) {
	if s == "" {
		return nil, nil
	}
	return base64.StdEncoding.DecodeString(s)
}

// DecodeBlobLegacy falls back to raw bytes when base64 decode fails (legacy rows).
func DecodeBlobLegacy(s string) ([]byte, error) {
	if s == "" {
		return nil, nil
	}
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return []byte(s), nil
}

// Fingerprint is SHA-256 hex over parts joined with a NUL separator.
func Fingerprint(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// FingerprintKey returns the first 8 bytes of SHA-256(pem) as hex (16 chars).
func FingerprintKey(pem string) string {
	sum := sha256.Sum256([]byte(pem))
	return hex.EncodeToString(sum[:8])
}
