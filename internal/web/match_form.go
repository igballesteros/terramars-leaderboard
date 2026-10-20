package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"terramars-leaderboard/internal/leaderboard"
	"terramars-leaderboard/internal/store"
)

const (
	minPlayers = 2
	maxPlayers = 5
)

// MatchForm holds exactly what was typed into the add-match form, as text, so
// the form can be shown again with the same values if something is wrong.
type MatchForm struct {
	Date string
	Rows []MatchFormRow
}

// MatchFormRow is one player row of the form.
type MatchFormRow struct {
	Player      string
	Alias       string
	Corporation string
	VPs         string
	Credits     string
}

// readMatchForm collects the submitted values. Every row has the same five
// inputs, so the browser sends e.g. player=A&player=B, and PostForm["player"]
// is the list of names in row order.
func readMatchForm(r *http.Request) (MatchForm, error) {
	err := r.ParseForm()
	if err != nil {
		return MatchForm{}, err
	}

	form := MatchForm{Date: strings.TrimSpace(r.PostForm.Get("date"))}

	players := r.PostForm["player"]
	aliases := r.PostForm["alias"]
	corporations := r.PostForm["corporation"]
	vps := r.PostForm["vps"]
	credits := r.PostForm["credits"]

	if len(aliases) != len(players) || len(corporations) != len(players) ||
		len(vps) != len(players) || len(credits) != len(players) {
		return MatchForm{}, fmt.Errorf("form rows have missing fields")
	}

	for i := range players {
		form.Rows = append(form.Rows, MatchFormRow{
			Player:      strings.TrimSpace(players[i]),
			Alias:       strings.TrimSpace(aliases[i]),
			Corporation: strings.TrimSpace(corporations[i]),
			VPs:         strings.TrimSpace(vps[i]),
			Credits:     strings.TrimSpace(credits[i]),
		})
	}

	return form, nil
}

// validate checks the form and turns it into store entries. It returns every
// problem it finds (not just the first), so they can all be fixed at once.
// A corporation may be left empty; otherwise it must be one of corporations.
func (form MatchForm) validate(corporations []string) ([]store.MatchEntry, []string) {
	problems := []string{}

	_, err := time.Parse(time.DateOnly, form.Date) // time.DateOnly is "2006-01-02"
	if err != nil {
		problems = append(problems, "Date must be a valid date (YYYY-MM-DD).")
	}

	if len(form.Rows) < minPlayers || len(form.Rows) > maxPlayers {
		problems = append(problems, fmt.Sprintf("A match needs %d to %d players.", minPlayers, maxPlayers))
	}

	entries := []store.MatchEntry{}
	seen := map[string]bool{}

	for i, row := range form.Rows {
		n := i + 1

		if row.Player == "" {
			problems = append(problems, fmt.Sprintf("Row %d: player name is required.", n))
		} else if seen[strings.ToLower(row.Player)] {
			problems = append(problems, fmt.Sprintf("Row %d: %s is already in this match.", n, row.Player))
		}
		seen[strings.ToLower(row.Player)] = true

		vps, err := strconv.Atoi(row.VPs)
		if err != nil || vps < 0 {
			problems = append(problems, fmt.Sprintf("Row %d: VPs must be a whole number, 0 or more.", n))
		}

		credits, err := strconv.Atoi(row.Credits)
		if err != nil || credits < 0 {
			problems = append(problems, fmt.Sprintf("Row %d: credits must be a whole number, 0 or more.", n))
		}

		// Save the listed spelling, so "ecoline" is stored as "Ecoline".
		corporation := row.Corporation
		if corporation != "" {
			listed, ok := leaderboard.FindCorporation(corporations, corporation)
			if ok {
				corporation = listed
			} else {
				problems = append(problems, fmt.Sprintf("Row %d: %s is not a known corporation.", n, row.Corporation))
			}
		}

		entries = append(entries, store.MatchEntry{
			PlayerName: row.Player,
			Result: leaderboard.MatchResult{
				Alias:         row.Alias,
				Corporation:   corporation,
				VictoryPoints: vps,
				Credits:       credits,
			},
		})
	}

	if len(problems) > 0 {
		return nil, problems
	}
	return entries, nil
}

// scoreEntries fills in placement and game points for every entry.
func scoreEntries(entries []store.MatchEntry) {
	results := []leaderboard.MatchResult{}
	for _, entry := range entries {
		results = append(results, entry.Result)
	}

	for i, scored := range leaderboard.ScoreMatch(results) {
		entries[i].Result = scored
	}
}
