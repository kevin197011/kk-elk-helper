// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package httpserver

import (
	"net/http"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/versionstamp"
)

// Version is GET /version. kksso mounts versionstamp.Handler itself so it
// does not import this package (httpserver pulls oidcrp).
func Version(w http.ResponseWriter, r *http.Request) {
	versionstamp.Handler(w, r)
}
