package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"terramars-leaderboard/internal/store"
)

func newTestServer() *Server {
	return NewServer(store.Players, store.Matches, store.Results)
}

func TestPages(t *testing.T) {
	tests := []struct {
		path    string
		want    []string
		notWant []string
	}{
		{
			path: "/latestmatch",
			want: []string{"Latest Match Played", "20260404", "Uchiha"},
		},
		{
			path:    "/lifetimevps",
			want:    []string{"Lifetime VPs Leaderboard", "20260404", "Niejo"},
			notWant: []string{"todays date"},
		},
		{
			path:    "/lifetimeplacements",
			want:    []string{"Overall Placements Leaderboard", "20260404", "Uchiha"},
			notWant: []string{"Todays date"},
		},
	}

	routes := newTestServer().Routes()

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("got status %d, want 200", rec.Code)
			}
			body := rec.Body.String()
			for _, s := range tt.want {
				if !strings.Contains(body, s) {
					t.Errorf("body missing %q", s)
				}
			}
			for _, s := range tt.notWant {
				if strings.Contains(body, s) {
					t.Errorf("body should not contain %q", s)
				}
			}
		})
	}
}

func TestRouting(t *testing.T) {
	tests := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/", http.StatusOK},
		{http.MethodGet, "/typo", http.StatusNotFound},
		{http.MethodPost, "/latestmatch", http.StatusMethodNotAllowed},
	}

	routes := newTestServer().Routes()

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

			if rec.Code != tt.want {
				t.Errorf("got status %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestEmptyServer(t *testing.T) {
	// A Server built with no data must answer 404, not crash.
	routes := NewServer(nil, nil, nil).Routes()

	for _, path := range []string{"/latestmatch", "/lifetimevps", "/lifetimeplacements"} {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: got status %d, want 404", path, rec.Code)
		}
	}
}
