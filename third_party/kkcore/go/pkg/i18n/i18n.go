// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package i18n localizes console API error messages (FR-CORE-GO-19).
// Locale is bound onto the response writer (like traceid) so WriteError
// keeps its signature.
package i18n

import (
	"net/http"
	"strings"
)

const (
	// Header is set by Bind; WriteError reads it (not sent to browsers as contract).
	Header = "X-KK-Locale"
	LangZH = "zh"
	LangEN = "en"
)

// byCode and byMessage are filled by messages_en.go, messages_zh.go, and catalog_en_gen.go.
var byCode = map[string]map[string]string{}
var byMessage = map[string]map[string]string{}

// RegisterCode adds or overrides an error_code translation for lang.
func RegisterCode(lang, code, text string) {
	if byCode[lang] == nil {
		byCode[lang] = map[string]string{}
	}
	byCode[lang][code] = text
}

// RegisterMessage maps a source message (usually English API text) to lang.
func RegisterMessage(lang, src, text string) {
	if byMessage[lang] == nil {
		byMessage[lang] = map[string]string{}
	}
	byMessage[lang][src] = text
}

// FromAcceptLanguage picks zh or en from Accept-Language (default zh).
func FromAcceptLanguage(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	if h == "" {
		return LangZH
	}
	// Prefer first tag that looks like en*
	parts := strings.Split(h, ",")
	for _, p := range parts {
		tag := strings.TrimSpace(strings.Split(p, ";")[0])
		if strings.HasPrefix(tag, "en") {
			return LangEN
		}
		if strings.HasPrefix(tag, "zh") {
			return LangZH
		}
	}
	return LangZH
}

// Bind stores locale on the response writer for WriteError.
func Bind(w http.ResponseWriter, r *http.Request) {
	if w == nil {
		return
	}
	lang := LangZH
	if r != nil {
		lang = FromAcceptLanguage(r.Header.Get("Accept-Language"))
	}
	w.Header().Set(Header, lang)
}

// LangFromWriter reads locale set by Bind (default zh).
func LangFromWriter(w http.ResponseWriter) string {
	if w == nil {
		return LangZH
	}
	lang := strings.TrimSpace(w.Header().Get(Header))
	if lang == LangEN {
		return LangEN
	}
	return LangZH
}

// Message localizes msg for lang.
// Source messages in handlers are English; ZH/EN tables supply display text.
// Exact message wins over generic error_code (e.g. invalid json > BAD_REQUEST).
func Message(lang, code, msg string) string {
	if lang != LangEN {
		lang = LangZH
	}
	// permission denied: roles:write style
	if strings.HasPrefix(msg, "permission denied") {
		if t, ok := byMessage[lang]["permission denied"]; ok {
			rest := strings.TrimPrefix(msg, "permission denied")
			if rest == "" {
				return t
			}
			return t + rest
		}
	}
	if t, ok := byMessage[lang][msg]; ok {
		return t
	}
	if code != "" {
		if t, ok := byCode[lang][code]; ok {
			return t
		}
	}
	return msg
}
