package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"terramars-leaderboard/internal/leaderboard"
)

// getAsAdmin requests path with the admin's session cookie.
func getAsAdmin(t *testing.T, routes http.Handler, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, req)
	return rec
}

func TestMatchListPage(t *testing.T) {
	s, cookie := newLoggedInServer(t)

	rec := getAsAdmin(t, s.Routes(), "/admin/matches", cookie)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	// Newest first, each with an Edit link and a Delete form.
	order := []string{
		"2026-04-04", `href="/admin/matches/4/edit"`, `action="/admin/matches/4/delete"`,
		"2026-03-03", `href="/admin/matches/3/edit"`,
		"2026-02-02",
		"2026-01-01", `action="/admin/matches/1/delete"`,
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
	for _, want := range []string{"<td>Fsdiaz</td>", `href="/admin/matches" aria-current="page"`, `action="/admin/logout"`} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestMatchListMessages(t *testing.T) {
	s, cookie := newLoggedInServer(t)
	routes := s.Routes()

	if body := getAsAdmin(t, routes, "/admin/matches?updated=1", cookie).Body.String(); !strings.Contains(body, "Match updated.") {
		t.Errorf("?updated=1 doesn't show \"Match updated.\"")
	}
	if body := getAsAdmin(t, routes, "/admin/matches?deleted=1", cookie).Body.String(); !strings.Contains(body, "Match deleted.") {
		t.Errorf("?deleted=1 doesn't show \"Match deleted.\"")
	}
}

func TestEditMatchPage(t *testing.T) {
	s, cookie := newLoggedInServer(t)

	rec := getAsAdmin(t, s.Routes(), "/admin/matches/2/edit", cookie)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	// The form posts to this match, and is filled in with the saved values.
	for _, want := range []string{
		"<h1>Edit match</h1>",
		`action="/admin/matches/2"`,
		`value="2026-02-02"`,
		`value="Uchiha"`, `value="Milo"`, `value="Tharsis Republic"`, `value="100"`, `value="54"`,
		"Save changes",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	// 5 rows + the hidden template row.
	if got := strings.Count(body, `name="player"`); got != 6 {
		t.Errorf("got %d player inputs, want 6", got)
	}
	// Rows are in finishing order: Uchiha (1st) before Fsdiaz (5th).
	if strings.Index(body, `value="Uchiha"`) > strings.Index(body, `value="Fsdiaz"`) {
		t.Errorf("rows are not in finishing order")
	}
}

func TestEditMatchPageNotFound(t *testing.T) {
	s, cookie := newLoggedInServer(t)
	routes := s.Routes()

	for _, path := range []string{"/admin/matches/99/edit", "/admin/matches/abc/edit"} {
		if rec := getAsAdmin(t, routes, path, cookie); rec.Code != http.StatusNotFound {
			t.Errorf("%s: got status %d, want 404", path, rec.Code)
		}
	}
}

func TestUpdateMatch(t *testing.T) {
	s, cookie := newLoggedInServer(t)

	// Match 1 becomes a 2-player match: fixing a typo'd date and scores.
	rec := postForm(t, s.Routes(), "/admin/matches/1", matchForm("2026-01-02",
		[5]string{"Saitama", "Tama", "credicor", "70", "5"},
		[5]string{"Niejo", "", "", "80", "1"},
	), cookie)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want 303; body: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/admin/matches?updated=1" {
		t.Errorf("redirected to %q", got)
	}

	data, err := s.store.LoadAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := leaderboard.ResultsForMatch(1, data.Results)
	want := []leaderboard.MatchResult{
		// Re-scored: Niejo now wins (12), Saitama is last of 2 (0).
		{MatchID: 1, PlayerID: 1, Alias: "Tama", Corporation: "Credicor", Placement: 2, VictoryPoints: 70, Credits: 5, GamePoints: 0},
		{MatchID: 1, PlayerID: 4, Placement: 1, VictoryPoints: 80, Credits: 1, GamePoints: 12},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("results:\ngot  %+v\nwant %+v", got, want)
	}
	if len(data.Matches) != 4 {
		t.Errorf("got %d matches, want 4", len(data.Matches))
	}
}

func TestUpdateMatchRejectsBadInput(t *testing.T) {
	s, cookie := newLoggedInServer(t)

	rec := postForm(t, s.Routes(), "/admin/matches/1", matchForm("2026-01-02",
		[5]string{"Saitama", "", "", "70", "5"},
	), cookie)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("got status %d, want 422", rec.Code)
	}
	body := rec.Body.String()
	// The edit form comes back (still posting to match 1), with the problem.
	for _, want := range []string{"A match needs 2 to 5 players.", `action="/admin/matches/1"`, "<h1>Edit match</h1>"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}

	// Nothing changed.
	data, err := s.store.LoadAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := leaderboard.ResultsForMatch(1, data.Results); len(got) != 5 {
		t.Errorf("match 1 has %d results, want the original 5", len(got))
	}
}

func TestUpdateMatchNotFound(t *testing.T) {
	s, cookie := newLoggedInServer(t)

	rec := postForm(t, s.Routes(), "/admin/matches/99", matchForm("2026-01-02",
		[5]string{"Saitama", "", "", "70", "5"},
		[5]string{"Niejo", "", "", "80", "1"},
	), cookie)

	if rec.Code != http.StatusNotFound {
		t.Errorf("got status %d, want 404", rec.Code)
	}
}

func TestDeleteMatch(t *testing.T) {
	s, cookie := newLoggedInServer(t)
	routes := s.Routes()

	rec := postForm(t, routes, "/admin/matches/4/delete", url.Values{}, cookie)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want 303", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/admin/matches?deleted=1" {
		t.Errorf("redirected to %q", got)
	}

	data, err := s.store.LoadAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Matches) != 3 || len(leaderboard.ResultsForMatch(4, data.Results)) != 0 {
		t.Errorf("match 4 was not deleted: %d matches left", len(data.Matches))
	}

	// The home page now shows match 3 as the latest.
	if body := get(t, routes, "/").Body.String(); !strings.Contains(body, "2026-03-03") {
		t.Errorf("home page doesn't show match 3 as the latest after deleting match 4")
	}

	// Deleting it again: 404.
	if rec := postForm(t, routes, "/admin/matches/4/delete", url.Values{}, cookie); rec.Code != http.StatusNotFound {
		t.Errorf("second delete: got status %d, want 404", rec.Code)
	}
}

func TestHeaderHasAdminLink(t *testing.T) {
	body := get(t, newTestServer(t).Routes(), "/").Body.String()

	if !strings.Contains(body, `<a href="/admin/matches">Admin</a>`) {
		t.Errorf("home page header has no Admin link")
	}
}
