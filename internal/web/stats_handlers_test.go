package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// get requests path from routes and returns the response.
func get(t *testing.T, routes http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestPlayersPage(t *testing.T) {
	rec := get(t, newTestServer(t).Routes(), "/players")

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	// All five players, A to Z, each linking to their page.
	order := []string{
		`href="/players/5">Fsdiaz</a>`,
		`href="/players/2">Karaguro</a>`,
		`href="/players/4">Niejo</a>`,
		`href="/players/1">Saitama</a>`,
		`href="/players/3">Uchiha</a>`,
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
	if !strings.Contains(body, `href="/players" aria-current="page"`) {
		t.Errorf("Players tab is not highlighted")
	}
}

func TestPlayerPage(t *testing.T) {
	rec := get(t, newTestServer(t).Routes(), "/players/3") // Uchiha

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	// The three sections, in order, with Uchiha's numbers.
	order := []string{
		"<h1>Uchiha</h1>",
		`Plays as <span class="alias">Milo</span>, <span class="alias">Miloca</span>`,
		"Latest match", `Played on <time datetime="2026-04-04">Apr 4, 2026</time>`, "1 of 5", "Phobolog",
		"Lifetime", `<span class="stat-value">323</span>`, "Total VPs · #2", "Game points · #1",
		"Match history", "Apr 4, 2026", "Mar 3, 2026", "Feb 2, 2026", "Jan 1, 2026",
	}
	last := -1
	for _, s := range order {
		i := strings.Index(body[last+1:], s)
		if i == -1 {
			t.Errorf("body missing %q (after the previous item)", s)
			continue
		}
		last += 1 + i
	}

	// Two wins in the history are marked, plus the latest match (also a win).
	if got := strings.Count(body, `class="leader"`); got != 3 {
		t.Errorf("got %d leader rows, want 3", got)
	}
}

func TestPlayerPageNotFound(t *testing.T) {
	routes := newTestServer(t).Routes()

	for _, path := range []string{"/players/99", "/players/abc", "/players/-1"} {
		if rec := get(t, routes, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: got status %d, want 404", path, rec.Code)
		}
	}
}

func TestCorporationsPage(t *testing.T) {
	rec := get(t, newTestServer(t).Routes(), "/corporations")

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	for _, want := range []string{
		"Wins per corporation",
		"VPs per corporation",
		// Ecoline: 3 played, 251 total, 83.7 average (one decimal).
		`<td>Ecoline</td><td class="num">83.7</td><td class="num">251</td><td class="num">3</td>`,
		// Credicor leads wins (1 win, A to Z), shown in gold.
		`<tr class="leader"><td>Credicor</td><td class="num">1</td><td class="num">2</td>`,
		`href="/corporations" aria-current="page"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}

	// Four corporations tie at 1 win: all four are gold in the wins table,
	// plus the top row of the VPs table.
	if got := strings.Count(body, `class="leader"`); got != 5 {
		t.Errorf("got %d leader rows, want 5", got)
	}
}

func TestStatsPagesEmptyDatabase(t *testing.T) {
	routes := NewServer(openTestStore(t)).Routes()

	tests := []struct {
		path string
		want string
	}{
		{"/players", "No players yet."},
		{"/corporations", "No corporations recorded yet."},
	}
	for _, tt := range tests {
		rec := get(t, routes, tt.path)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: got status %d, want 200", tt.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tt.want) {
			t.Errorf("%s: body missing %q", tt.path, tt.want)
		}
	}
}
