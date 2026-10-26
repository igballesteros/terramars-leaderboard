package web

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
)

// The templates are compiled into the binary, so the server works no matter
// which directory it is started from.
//
//go:embed templates/*.tmpl
var templateFS embed.FS

// Parsed once at startup; a broken template stops the server immediately.
// Funcs must come before parsing, so the templates can use templateFuncs.
var templates = template.Must(template.New("").Funcs(templateFuncs).ParseFS(templateFS, "templates/*.tmpl"))

// render executes the named template into a buffer first, so a template error
// returns a clean 500 instead of half a page. status is the HTTP status code
// to send with the page (usually http.StatusOK).
func render(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer

	err := templates.ExecuteTemplate(&buf, name, data)
	if err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	buf.WriteTo(w)
}
