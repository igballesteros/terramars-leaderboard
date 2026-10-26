package leaderboard

import (
	"cmp"
	"slices"
)

// CorporationRow is one corporation's record across all matches.
type CorporationRow struct {
	Corporation string
	Played      int     // how many times someone played it
	Wins        int     // how many of those finished 1st
	TotalVPs    int     // VPs scored with it, added up
	AverageVPs  float64 // TotalVPs / Played
}

// buildCorporationStats adds up each corporation's results. Results with no
// corporation recorded are skipped.
func buildCorporationStats(results []MatchResult) []CorporationRow {
	byName := make(map[string]CorporationRow)

	for _, result := range results {
		if result.Corporation == "" {
			continue
		}
		row := byName[result.Corporation]
		row.Corporation = result.Corporation
		row.Played++
		row.TotalVPs += result.VictoryPoints
		if result.Placement == 1 {
			row.Wins++
		}
		byName[result.Corporation] = row
	}

	rows := []CorporationRow{}
	for _, row := range byName {
		row.AverageVPs = float64(row.TotalVPs) / float64(row.Played)
		rows = append(rows, row)
	}
	return rows
}

// BuildCorporationWins ranks corporations by wins (high to low), then name (A to Z).
func BuildCorporationWins(results []MatchResult) []CorporationRow {
	rows := buildCorporationStats(results)

	slices.SortFunc(rows, func(a, b CorporationRow) int {
		return cmp.Or(
			cmp.Compare(b.Wins, a.Wins),
			cmp.Compare(a.Corporation, b.Corporation),
		)
	})
	return rows
}

// BuildCorporationVPs ranks corporations by average VPs, then total VPs (both
// high to low), then name (A to Z). Average comes first so a corporation that
// is picked often doesn't win just by being played more.
func BuildCorporationVPs(results []MatchResult) []CorporationRow {
	rows := buildCorporationStats(results)

	slices.SortFunc(rows, func(a, b CorporationRow) int {
		return cmp.Or(
			cmp.Compare(b.AverageVPs, a.AverageVPs),
			cmp.Compare(b.TotalVPs, a.TotalVPs),
			cmp.Compare(a.Corporation, b.Corporation),
		)
	})
	return rows
}
