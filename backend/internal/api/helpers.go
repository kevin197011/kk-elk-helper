// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/apiresponse"
	"github.com/kevin197011/kkelk/internal/authctx"
	"github.com/kevin197011/kkelk/internal/worker/notifier"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	apiresponse.WriteJSON(w, code, v)
}

func writeOK(w http.ResponseWriter, v any) {
	writeJSON(w, http.StatusOK, v)
}

func writeCreated(w http.ResponseWriter, v any) {
	writeJSON(w, http.StatusCreated, v)
}

func writeItems[T any](w http.ResponseWriter, items []T) {
	apiresponse.WriteItems(w, items)
}

func writeList(w http.ResponseWriter, items any, total, page, perPage int) {
	apiresponse.WriteList(w, items, total, page, perPage)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	apiresponse.WriteError(w, code, "ERROR", msg)
}

func writeStoreErr(w http.ResponseWriter, err error) {
	if errors.Is(err, notifier.ErrBadWebhook) {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeErr(w, http.StatusInternalServerError, err.Error())
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func uintParam(r *http.Request, name string) (uint, error) {
	id, err := strconv.ParseUint(chi.URLParam(r, name), 10, 32)
	return uint(id), err
}

func readLimit(r io.ReadCloser) io.ReadCloser {
	return http.MaxBytesReader(nil, r, 1<<20)
}

func frontendBase(r *http.Request, fallback string) string {
	if fallback != "" {
		return strings.TrimRight(fallback, "/")
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func actorID(r *http.Request) uint {
	a := authctx.Get(r.Context())
	if a == nil {
		return 0
	}
	return a.UserID
}
