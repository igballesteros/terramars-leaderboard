package web

import "testing"

func TestFormatDate(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"2026-04-04", "Apr 4, 2026"},
		{"2025-12-20", "Dec 20, 2025"},
		{"2026-01-01", "Jan 1, 2026"},
		{"not a date", "not a date"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := formatDate(tt.in); got != tt.want {
			t.Errorf("formatDate(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
