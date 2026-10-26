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

// newTestServer returns a Server backed by a database filled with the test
// fixtures (fixtures_test.go).
func newTestServer(t *testing.T) *Server {
	t.Helper()

	st := openTestStore(t)
	if err := st.Seed(context.Background(), testPlayers, testMatches, testResults); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return NewServer(st)
}

func TestRouting(t *testing.T) {
	tests := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/", http.StatusOK},
		{http.MethodGet, "/typo", http.StatusNotFound},
		{http.MethodPost, "/", http.StatusMethodNotAllowed},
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

func TestDatabaseError(t *testing.T) {
	// If the database can't be read, pages answer 500 instead of crashing.
	st := openTestStore(t)
	st.Close()
	routes := NewServer(st).Routes()

	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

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
		`Played on <time datetime="2026-04-04">Apr 4, 2026</time>`,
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
	// Each name links to that player's page.
	for _, link := range []string{
		`href="/players/1">Saitama</a>`,
		`href="/players/3">Uchiha</a>`,
		`href="/players/4">Niejo</a>`,
	} {
		if !strings.Contains(body, link) {
			t.Errorf("body missing player link %q", link)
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

func TestStylesheet(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer(t).Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/style.css", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/css") {
		t.Errorf("Content-Type = %q, want text/css", got)
	}
	if !strings.Contains(rec.Body.String(), "--bg-page") {
		t.Errorf("body doesn't look like our stylesheet")
	}
}

func TestPagesUseTheLayout(t *testing.T) {
	s, cookie := newLoggedInServer(t)
	routes := s.Routes()

	for _, path := range []string{"/", "/players", "/players/1", "/corporations", "/admin/login", "/admin/matches/new"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			routes.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("got status %d, want 200", rec.Code)
			}
			body := rec.Body.String()
			for _, want := range []string{
				`<link rel="stylesheet" href="/static/style.css">`,
				`<meta name="viewport"`,
				`class="site-name" href="/"`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("body missing %q", want)
				}
			}
		})
	}
}

func TestHomePageMarksLeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer(t).Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	// One leader row per table: Uchiha won the latest match, Niejo leads
	// lifetime VPs, Uchiha leads lifetime placements.
	body := rec.Body.String()
	if got := strings.Count(body, `class="leader"`); got != 3 {
		t.Errorf("got %d leader rows, want 3", got)
	}
}

func TestFontsAreServed(t *testing.T) {
	routes := newTestServer(t).Routes()

	for _, name := range []string{
		"saira-semi-condensed-600.woff2", "saira-semi-condensed-700.woff2",
		"ubuntu-400.woff2", "ubuntu-500.woff2", "ubuntu-700.woff2",
	} {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/fonts/"+name, nil))

		if rec.Code != http.StatusOK {
			t.Errorf("%s: got status %d, want 200", name, rec.Code)
			continue
		}
		if got := rec.Header().Get("Content-Type"); got != "font/woff2" {
			t.Errorf("%s: Content-Type = %q, want font/woff2", name, got)
		}
		if !strings.HasPrefix(rec.Body.String(), "wOF2") {
			t.Errorf("%s: body is not a WOFF2 file", name)
		}
	}
}

func TestNoExternalRequests(t *testing.T) {
	// Pages load nothing from other servers (fonts are self-hosted).
	body := get(t, newTestServer(t).Routes(), "/").Body.String()

	for _, external := range []string{"https://", "http://", "//fonts."} {
		if strings.Contains(body, external) {
			t.Errorf("home page refers to an external URL (%q)", external)
		}
	}
}
