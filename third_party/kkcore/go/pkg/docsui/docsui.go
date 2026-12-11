// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

// Package docsui serves the shared KK online integration-doc shell.
// Tokens and chrome follow @kkcore/web theme.css (light/dark via kk_theme).
package docsui

import (
	_ "embed"
	"html/template"
	"net/http"
	"strings"
)

//go:embed theme.css
var themeCSS string

//go:embed page.html
var pageHTML string

var pageTmpl = template.Must(template.New("docsui").Parse(pageHTML))

// Options configures the markdown integration page.
type Options struct {
	Title       string
	ConsoleHref string
}

type pageData struct {
	Title       string
	ConsoleHref string
	CSS         template.CSS
}

// ThemeCSS is the shared docs stylesheet (theme tokens + shell + prose).
func ThemeCSS() string { return themeCSS }

// MarkdownPage returns the themed HTML shell that fetches /api/docs/integration.md.
func MarkdownPage(opt Options) []byte {
	if strings.TrimSpace(opt.Title) == "" {
		opt.Title = "接入文档"
	}
	if strings.TrimSpace(opt.ConsoleHref) == "" {
		opt.ConsoleHref = "/"
	}
	var b strings.Builder
	_ = pageTmpl.Execute(&b, pageData{
		Title:       opt.Title,
		ConsoleHref: opt.ConsoleHref,
		CSS:         template.CSS(themeCSS),
	})
	return []byte(b.String())
}

func setHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
}

// WriteMarkdown writes MarkdownPage to w.
func WriteMarkdown(w http.ResponseWriter, opt Options) {
	setHeaders(w)
	_, _ = w.Write(MarkdownPage(opt))
}
