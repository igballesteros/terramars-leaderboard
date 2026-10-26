package web

import (
	"embed"
	"io/fs"
	"net/http"
)

// The stylesheet (and any other static files) are compiled into the binary,
// like the templates.
//
//go:embed static
var staticFS embed.FS

// staticFiles serves the files in the static folder at /static/<name>,
// e.g. static/style.css at /static/style.css.
func staticFiles() http.Handler {
	// fs.Sub makes "static" the root, so the file is "style.css", not "static/style.css".
	files, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err) // only fails if the folder name above is wrong
	}
	return http.StripPrefix("/static/", http.FileServerFS(files))
}
