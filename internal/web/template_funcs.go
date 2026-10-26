package web

import (
	"html/template"
	"time"
)

// templateFuncs are extra functions the templates can call, e.g. {{ date .DatePlayed }}.
var templateFuncs = template.FuncMap{
	"date": formatDate,
}

// formatDate turns an ISO date ("2026-04-04") into "Apr 4, 2026". Anything
// that isn't a valid ISO date is shown unchanged, so a bad value is visible
// instead of hidden.
func formatDate(iso string) string {
	t, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return t.Format("Jan 2, 2006")
}
