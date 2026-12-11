// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package oidcrp

import (
	"testing"

	kkcrypto "github.com/kevin/kk-aiops/kkcore/go/pkg/crypto"
)

func TestSealOpenSecret(t *testing.T) {
	key := kkcrypto.DeriveKey("test-oidc-secret-key")
	sealed, err := SealSecret(key, "s3cret")
	if err != nil {
		t.Fatal(err)
	}
	if !IsSealedSecret(sealed) {
		t.Fatalf("expected sealed: %q", sealed)
	}
	got, err := OpenSecret(key, sealed)
	if err != nil || got != "s3cret" {
		t.Fatalf("open: %q %v", got, err)
	}
	// legacy plaintext
	got, err = OpenSecret(key, "legacy-plain")
	if err != nil || got != "legacy-plain" {
		t.Fatalf("legacy: %q %v", got, err)
	}
	// idempotent seal
	again, err := SealSecret(key, sealed)
	if err != nil || again != sealed {
		t.Fatalf("reseal: %q %v", again, err)
	}
}
