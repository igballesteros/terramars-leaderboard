package leaderboard

import (
	"cmp"
	"slices"
)

type MatchRow struct {
	PlayerID      int64
	Name          string
	Alias         string
	Corporation   string
	Placement     int
	VictoryPoints int
	Credits       int
	GamePoints    int
}

// sortResultsVPs returns a sorted copy of results; the input is left untouched.
// Order: VPs (high to low), credits (high to low), recorded placement, player id.
func sortResultsVPs(results []MatchResult) []MatchResult {
	sorted := slices.Clone(results)

	slices.SortFunc(sorted, func(a, b MatchResult) int {
		return cmp.Or(
			cmp.Compare(b.VictoryPoints, a.VictoryPoints),
			cmp.Compare(b.Credits, a.Credits),
			cmp.Compare(a.Placement, b.Placement),
			cmp.Compare(a.PlayerID, b.PlayerID),
		)
	})
	return sorted
}

// BuildMatch ranks the results of a single match.
func BuildMatch(results []MatchResult, players []Player) []MatchRow {
	if len(results) == 0 {
		return []MatchRow{}
	}

	sorted := sortResultsVPs(results)
	playerMap := buildPlayerMap(players)

	matchLeaderboard := []MatchRow{}

	for _, result := range sorted {
		matchLeaderboard = append(matchLeaderboard, MatchRow{
			PlayerID:      result.PlayerID,
			Name:          playerName(playerMap, result.PlayerID, result.Alias),
			Alias:         result.Alias,
			Corporation:   result.Corporation,
			Placement:     result.Placement,
			VictoryPoints: result.VictoryPoints,
			Credits:       result.Credits,
			GamePoints:    result.GamePoints,
		})
	}

	return matchLeaderboard
}
