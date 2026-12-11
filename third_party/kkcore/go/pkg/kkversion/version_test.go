// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package kkversion_test

import (
	"regexp"
	"testing"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/kkversion"
)

func TestVersionSemver(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(kkversion.Version) {
		t.Fatalf("Version %q is not MAJOR.MINOR.PATCH", kkversion.Version)
	}
}
