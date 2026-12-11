// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package oidcrp

import (
	"strings"

	kkcrypto "github.com/kevin/kk-aiops/kkcore/go/pkg/crypto"
)

// sealedPrefix marks OIDC client secrets encrypted at rest (TEXT / JSON / KV).
const sealedPrefix = "enc:"

// SealSecret encrypts plaintext for DB/settings storage (AES-GCM + EncodeBlob).
// Empty plaintext or empty key returns plaintext unchanged (callers should ensure key in prod).
func SealSecret(key []byte, plaintext string) (string, error) {
	plaintext = strings.TrimSpace(plaintext)
	if plaintext == "" {
		return "", nil
	}
	if IsSealedSecret(plaintext) {
		return plaintext, nil
	}
	if len(key) == 0 {
		return plaintext, nil
	}
	ct, err := kkcrypto.Encrypt(key, []byte(plaintext))
	if err != nil {
		return "", err
	}
	return sealedPrefix + kkcrypto.EncodeBlob(ct), nil
}

// OpenSecret decrypts a sealed secret. Legacy plaintext (no prefix) is returned as-is.
func OpenSecret(key []byte, stored string) (string, error) {
	stored = strings.TrimSpace(stored)
	if stored == "" {
		return "", nil
	}
	if !IsSealedSecret(stored) {
		return stored, nil
	}
	if len(key) == 0 {
		return "", errMissingKey
	}
	raw, err := kkcrypto.DecodeBlob(strings.TrimPrefix(stored, sealedPrefix))
	if err != nil {
		return "", err
	}
	pt, err := kkcrypto.Decrypt(key, raw)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}

// IsSealedSecret reports whether value was produced by SealSecret.
func IsSealedSecret(stored string) bool {
	return strings.HasPrefix(strings.TrimSpace(stored), sealedPrefix)
}

type sealError string

func (e sealError) Error() string { return string(e) }

const errMissingKey sealError = "oidcrp: encryption key required to open sealed secret"
