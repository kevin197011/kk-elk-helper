// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package timezone

import "testing"

func TestLoadEmptyUTC(t *testing.T) {
	if Load("") != UTC() {
		t.Fatal("empty name must be UTC")
	}
}

func TestLoadBelgrade(t *testing.T) {
	loc := Load("Europe/Belgrade")
	if loc.String() != "Europe/Belgrade" {
		t.Fatalf("got %s", loc)
	}
}

func TestLoadInvalidFallsBackUTC(t *testing.T) {
	if Load("Not/AZone") != UTC() {
		t.Fatal("invalid must fall back to UTC")
	}
}
