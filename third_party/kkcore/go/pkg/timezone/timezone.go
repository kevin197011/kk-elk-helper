// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package timezone holds shared IANA helpers for KK multi-region time.
// Process/API/storage use UTC. Calendar schedules pass an explicit IANA name.
package timezone

import "time"

// DisplayFallback is the UI fallback when preference and browser zone are unavailable
// (matches @kkcore/web KK_TIMEZONE).
const DisplayFallback = "Asia/Hong_Kong"

// UTC is the process/API/storage location.
func UTC() *time.Location { return time.UTC }

// Load returns the named IANA location, or UTC if name is empty / invalid.
func Load(name string) *time.Location {
	if name == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}
