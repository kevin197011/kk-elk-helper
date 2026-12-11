// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package kkversion holds the shared kkcore release number (same string as @kkcore/web).
package kkversion

// Version is the kkcore library semver. Keep in sync with kkcore/web/package.json
// and the version column in kkcore/docs/REQUIREMENTS.md. Monorepo products use
// replace → ../../kkcore/go, so this is documentation / introspection, not module
// selection.
const Version = "2.14.117"
