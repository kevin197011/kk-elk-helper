// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package spa serves embedded Vite/React console assets with SPA fallback.
package spa

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Handler serves static files from fsys. Missing paths fall back to index.html
// for client-side routing, except missing files under assets/ (hashed Vite
// chunks), which return 404 so browsers do not treat HTML as a module script.
// GET /favicon.ico serves favicon.svg as image/svg+xml when present — browsers
// request .ico on JSON pages like /version that have no HTML <link rel="icon">.
func dirHasIndex(fsys fs.FS, dir string) bool {
	_, err := fs.Stat(fsys, path.Join(dir, "index.html"))
	return err == nil
}

func Handler(fsys fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if p == "" || p == "." {
			p = "index.html"
		}
		if p == "favicon.ico" {
			if b, err := fs.ReadFile(fsys, "favicon.svg"); err == nil {
				w.Header().Set("Content-Type", "image/svg+xml")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(b)
				return
			}
		}
		info, err := fs.Stat(fsys, p)
		// Missing path, or a directory without its own index.html (e.g. Vite
		// "assets/" colliding with an SPA route /assets): serve the SPA shell.
		if err != nil || (info.IsDir() && !dirHasIndex(fsys, p)) {
			// Hashed Vite chunks under assets/ must 404 when missing. Falling back
			// to index.html makes browsers reject the response as a module script
			// (MIME text/html) — common after a redeploy with a stale tab.
			if err != nil && strings.HasPrefix(p, "assets/") {
				http.NotFound(w, r)
				return
			}
			b, err := fs.ReadFile(fsys, "index.html")
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = w.Write(b)
			return
		}
		if strings.HasSuffix(p, ".html") {
			w.Header().Set("Cache-Control", "no-cache")
		}
		fileServer.ServeHTTP(w, r)
	})
}
