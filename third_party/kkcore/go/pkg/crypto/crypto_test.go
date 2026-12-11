// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package crypto_test

import (
	"bytes"
	"testing"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/crypto"
)

func TestEncryptRoundTrip(t *testing.T) {
	key := bytes.Repeat([]byte{0x42}, 32)
	plain := []byte("kkcore-secret")
	enc, err := crypto.Encrypt(key, plain)
	if err != nil {
		t.Fatal(err)
	}
	got, err := crypto.Decrypt(key, enc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("got %q want %q", got, plain)
	}
}

func TestHashPassword(t *testing.T) {
	h, err := crypto.HashPassword("passw0rd")
	if err != nil {
		t.Fatal(err)
	}
	if !crypto.CheckPassword(h, "passw0rd") {
		t.Fatal("expected match")
	}
	if crypto.CheckPassword(h, "wrong") {
		t.Fatal("expected mismatch")
	}
	if crypto.CheckPassword("", "x") {
		t.Fatal("empty hash must fail")
	}
}

func TestHashTokenStable(t *testing.T) {
	a := crypto.HashToken("tok", []byte("pepper"))
	b := crypto.HashToken("tok", []byte("pepper"))
	if a != b || a == "" {
		t.Fatalf("unstable or empty hash: %q %q", a, b)
	}
}

func TestMaskSecret(t *testing.T) {
	if crypto.MaskSecret("short") != "****" {
		t.Fatal("short")
	}
	m := crypto.MaskSecret("abcdefghijklmnop")
	if m != "abcd...mnop" {
		t.Fatalf("got %q", m)
	}
}

func TestDeriveKeyAndDigests(t *testing.T) {
	k := crypto.DeriveKey("secret")
	if len(k) != 32 {
		t.Fatalf("key len %d", len(k))
	}
	if crypto.HashAPIToken("tok") != crypto.SHA256Hex("tok") || crypto.HashAPIToken("tok") == "" {
		t.Fatal("HashAPIToken")
	}
	if crypto.Fingerprint("a", "b") == "" {
		t.Fatal("Fingerprint")
	}
	if len(crypto.FingerprintKey("pem")) != 16 {
		t.Fatal("FingerprintKey")
	}
}

func TestRandomAndBlob(t *testing.T) {
	h, err := crypto.RandomHex(8)
	if err != nil || len(h) != 16 {
		t.Fatalf("RandomHex %q %v", h, err)
	}
	u, err := crypto.RandomURLSafe(8)
	if err != nil || u == "" {
		t.Fatal(err)
	}
	id, err := crypto.PrefixedID("pre_", 4)
	if err != nil || id[:4] != "pre_" {
		t.Fatalf("%q %v", id, err)
	}
	if crypto.NewID() == "" {
		t.Fatal("NewID")
	}
	enc := crypto.EncodeBlob([]byte{1, 2, 3})
	dec, err := crypto.DecodeBlob(enc)
	if err != nil || !bytes.Equal(dec, []byte{1, 2, 3}) {
		t.Fatal(err)
	}
	leg, err := crypto.DecodeBlobLegacy("not-base64!!")
	if err != nil || string(leg) != "not-base64!!" {
		t.Fatal(err)
	}
}
