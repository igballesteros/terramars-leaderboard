package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// postForm sends values to the handler the way a browser submits a form,
// along with any cookies given (e.g. the session cookie).
func postForm(t *testing.T, routes http.Handler, path string, values url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, req)
	return rec
}

// matchForm builds form values for a match. Each row is
// {player, alias, corporation, vps, credits}.
func matchForm(date string, rows ...[5]string) url.Values {
	values := url.Values{"date": {date}}
	for _, row := range rows {
		values.Add("player", row[0])
		values.Add("alias", row[1])
		values.Add("corporation", row[2])
		values.Add("vps", row[3])
		values.Add("credits", row[4])
	}
	return values
}

func TestNewMatchPage(t *testing.T) {
	s, cookie := newLoggedInServer(t)
	req := httptest.NewRequest(http.MethodGet, "/admin/matches/new", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	body := rec.Body.String()

	// Existing players and corporations (official + already used) are offered as suggestions.
	for _, want := range []string{
		`<option value="Saitama">`, `<option value="Fsdiaz">`, `action="/admin/matches"`,
		`list="corporations"`, `<option value="Tharsis Republic">`, `<option value="Aridor">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	// Two empty rows to start with, plus the hidden template row.
	if got := strings.Count(body, `name="player"`); got != 3 {
		t.Errorf("got %d player inputs, want 3 (2 rows + template)", got)
	}
}

func TestCreateMatch(t *testing.T) {
	s, cookie := newLoggedInServer(t)
	routes := s.Routes()

	rec := postForm(t, routes, "/admin/matches", matchForm("2026-05-05",
		[5]string{"Saitama", "", "ecoline", "70", "10"}, // saved as "Ecoline"
		[5]string{"Guest Gary", "GG", "", "85", "3"},    // corporation may be left empty
		[5]string{"uchiha", "", "Credicor", "70", "10"}, // exact tie with Saitama; lower case still finds Uchiha
	), cookie)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("got status %d, want 303; body: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/admin/matches/new?saved=1" {
		t.Errorf("redirected to %q", got)
	}

	// The new match is now the latest one, scored with formula B and a shared 2nd place.
	data, err := s.store.LoadAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		PlayerID                        int64
		Placement, GamePoints, VPs, Crd int
	}
	got := []row{}
	for _, r := range data.Results {
		if r.MatchID == 5 {
			got = append(got, row{r.PlayerID, r.Placement, r.GamePoints, r.VictoryPoints, r.Credits})
		}
	}
	want := []row{
		{1, 2, 6, 70, 10}, // Saitama: shared 2nd of 3 → 6
		{3, 2, 6, 70, 10}, // Uchiha (existing id 3): shared 2nd → 6
		{6, 1, 12, 85, 3}, // Guest Gary: new player id 6, 1st → 12
	}
	if len(got) != len(want) {
		t.Fatalf("got %d results for match 5, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("result %d: got %+v, want %+v", i, got[i], want[i])
		}
	}

	// The corporation is saved with its listed spelling.
	for _, r := range data.Results {
		if r.MatchID == 5 && r.PlayerID == 1 && r.Corporation != "Ecoline" {
			t.Errorf("Saitama's corporation saved as %q, want Ecoline", r.Corporation)
		}
	}

	// And the home page shows it as the latest match.
	page := httptest.NewRecorder()
	routes.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(page.Body.String(), "Played on 2026-05-05") || !strings.Contains(page.Body.String(), "Guest Gary") {
		t.Errorf("home page doesn't show the new match")
	}
}

func TestCreateMatchRejectsBadInput(t *testing.T) {
	ok := [5]string{"Saitama", "", "", "70", "10"}

	tests := []struct {
		name   string
		values url.Values
		want   string // a problem message the page must show
	}{
		{"one player", matchForm("2026-05-05", ok), "A match needs 2 to 5 players."},
		{"six players", matchForm("2026-05-05",
			[5]string{"A", "", "", "1", "1"}, [5]string{"B", "", "", "1", "1"}, [5]string{"C", "", "", "1", "1"},
			[5]string{"D", "", "", "1", "1"}, [5]string{"E", "", "", "1", "1"}, [5]string{"F", "", "", "1", "1"},
		), "A match needs 2 to 5 players."},
		{"bad date", matchForm("05/05/2026", ok, [5]string{"Niejo", "", "", "60", "1"}), "Date must be a valid date"},
		{"missing name", matchForm("2026-05-05", ok, [5]string{"", "", "", "60", "1"}), "Row 2: player name is required."},
		{"same player twice", matchForm("2026-05-05", ok, [5]string{"SAITAMA", "", "", "60", "1"}), "Row 2: SAITAMA is already in this match."},
		{"negative VPs", matchForm("2026-05-05", ok, [5]string{"Niejo", "", "", "-5", "1"}), "Row 2: VPs must be a whole number, 0 or more."},
		{"text credits", matchForm("2026-05-05", ok, [5]string{"Niejo", "", "", "60", "lots"}), "Row 2: credits must be a whole number, 0 or more."},
		{"unknown corporation", matchForm("2026-05-05", ok, [5]string{"Niejo", "", "Tharsis Repulic", "60", "1"}), "Row 2: Tharsis Repulic is not a known corporation."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, cookie := newLoggedInServer(t)

			rec := postForm(t, s.Routes(), "/admin/matches", tt.values, cookie)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("got status %d, want 422", rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("page doesn't show %q", tt.want)
			}
			// What was typed is kept, so nothing has to be re-entered.
			if !strings.Contains(rec.Body.String(), `value="Saitama"`) {
				t.Errorf("typed values were not kept in the form")
			}

			// Nothing was saved.
			data, err := s.store.LoadAll(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if len(data.Matches) != 4 || len(data.Players) != 5 {
				t.Errorf("bad input was saved: %d matches, %d players", len(data.Matches), len(data.Players))
			}
		})
	}
}

func TestCreateMatchWithMissingFields(t *testing.T) {
	// A form that wasn't made by our page (e.g. a hand-made request).
	values := url.Values{"date": {"2026-05-05"}, "player": {"A", "B"}, "vps": {"1"}}

	s, cookie := newLoggedInServer(t)
	rec := postForm(t, s.Routes(), "/admin/matches", values, cookie)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want 400", rec.Code)
	}
}
