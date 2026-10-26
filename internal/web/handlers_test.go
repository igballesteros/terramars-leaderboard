package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"terramars-leaderboard/internal/store"
)

// openTestStore creates a fresh database in a temporary folder that Go
// deletes when the test ends.
func openTestStore(t *testing.T) *store.Store {
	t.Helper()

	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// newTestServer returns a Server backed by a database filled with the mock data.
func newTestServer(t *testing.T) *Server {
	t.Helper()

	st := openTestStore(t)
	if _, err := st.SeedIfEmpty(context.Background()); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return NewServer(st)
}

func TestPages(t *testing.T) {
	tests := []struct {
		path    string
		want    []string
		notWant []string
	}{
		{
			path: "/latestmatch",
			want: []string{"Latest Match Played", "2026-04-04", "Uchiha"},
		},
		{
			path:    "/lifetimevps",
			want:    []string{"Lifetime VPs Leaderboard", "2026-04-04", "Niejo"},
			notWant: []string{"todays date"},
		},
		{
			path:    "/lifetimeplacements",
			want:    []string{"Overall Placements Leaderboard", "2026-04-04", "Uchiha"},
			notWant: []string{"Todays date"},
		},
	}

	routes := newTestServer(t).Routes()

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

	routes := newTestServer(t).Routes()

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

func TestEmptyDatabase(t *testing.T) {
	// A database with no matches must answer 404, not crash.
	routes := NewServer(openTestStore(t)).Routes()

	for _, path := range []string{"/latestmatch", "/lifetimevps", "/lifetimeplacements"} {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: got status %d, want 404", path, rec.Code)
		}
	}
}

func TestDatabaseError(t *testing.T) {
	// If the database can't be read, pages answer 500 instead of crashing.
	st := openTestStore(t)
	st.Close()
	routes := NewServer(st).Routes()

	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/latestmatch", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("got status %d, want 500", rec.Code)
	}
}

func TestHomePage(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer(t).Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	// The welcome message, then the three tables in this order.
	order := []string{
		"Welcome to the Terraforming Mars Leaderboard!",
		"Latest match",
		"Played on 2026-04-04",
		"Lifetime VPs",
		"Lifetime placements",
	}
	last := -1
	for _, s := range order {
		i := strings.Index(body, s)
		if i == -1 {
			t.Errorf("body missing %q", s)
			continue
		}
		if i < last {
			t.Errorf("%q is out of order", s)
		}
		last = i
	}

	// Each section is a real table with rows.
	if got := strings.Count(body, "<table>"); got != 3 {
		t.Errorf("got %d tables, want 3", got)
	}
	for _, name := range []string{"Saitama", "Uchiha", "Niejo"} {
		if !strings.Contains(body, "<td>"+name+"</td>") {
			t.Errorf("no table cell for %s", name)
		}
	}
}

func TestHomePageEmptyDatabase(t *testing.T) {
	rec := httptest.NewRecorder()
	NewServer(openTestStore(t)).Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Welcome to the Terraforming Mars Leaderboard!") {
		t.Errorf("body missing the welcome message")
	}
	if !strings.Contains(body, "No matches have been played yet.") {
		t.Errorf("body missing the no-matches message")
	}
	if strings.Contains(body, "<table>") {
		t.Errorf("empty database should show no tables")
	}
}
