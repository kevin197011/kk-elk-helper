// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package otelx

import (
	"context"
	"testing"
)

func TestEnabledDefaultOff(t *testing.T) {
	t.Setenv("OTEL_ENABLED", "")
	if Enabled() {
		t.Fatal("empty OTEL_ENABLED should be off")
	}
	stop := Start(context.Background(), "kk-test")
	if err := stop(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestEnabledTokens(t *testing.T) {
	for _, v := range []string{"1", "true", "TRUE", "yes", "on"} {
		t.Setenv("OTEL_ENABLED", v)
		if !Enabled() {
			t.Fatalf("%q should enable", v)
		}
	}
	for _, v := range []string{"0", "false", "no", "off", "maybe"} {
		t.Setenv("OTEL_ENABLED", v)
		if Enabled() {
			t.Fatalf("%q should stay off", v)
		}
	}
}
