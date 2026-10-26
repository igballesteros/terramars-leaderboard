package leaderboard

import (
	"cmp"
	"slices"
	"strings"
)

// MatchListRow is one match on the admin match list.
type MatchListRow struct {
	MatchID    int64
	DatePlayed string
	Players    int
	Winners    string // the 1st-place name, or several joined by ", " for a tie
}

// BuildMatchList lists every match, newest first (by date, then by match id
// for two matches on the same day).
func BuildMatchList(matches []Match, results []MatchResult, players []Player) []MatchListRow {
	rows := []MatchListRow{}

	for _, match := range matches {
		row := MatchListRow{MatchID: match.ID, DatePlayed: match.DatePlayed}
		winners := []string{}

		// BuildMatch sorts by VPs and credits, so tied winners come out in a stable order.
		for _, result := range BuildMatch(ResultsForMatch(match.ID, results), players) {
			row.Players++
			if result.Placement == 1 {
				winners = append(winners, result.Name)
			}
		}
		row.Winners = strings.Join(winners, ", ")
		rows = append(rows, row)
	}

	slices.SortFunc(rows, func(a, b MatchListRow) int {
		return cmp.Or(
			cmp.Compare(b.DatePlayed, a.DatePlayed),
			cmp.Compare(b.MatchID, a.MatchID),
		)
	})
	return rows
}
