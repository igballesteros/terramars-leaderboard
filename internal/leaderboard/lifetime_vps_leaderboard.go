package leaderboard

import (
	"cmp"
	"slices"
)

type LifetimeVPsRow struct {
	PlayerID      string
	Name          string
	VictoryPoints int
}

// sortLifetimeVps orders players by total VPs (high to low), then name (A to Z),
// then player id.
func sortLifetimeVps(lifetimeVpsMap map[string]int, players []Player) []LifetimeVPsRow {
	lifetimeVpsLeaderboard := []LifetimeVPsRow{}
	playerMap := buildPlayerMap(players)

	for playerID, totalVps := range lifetimeVpsMap {
		lifetimeVpsLeaderboard = append(lifetimeVpsLeaderboard, LifetimeVPsRow{
			PlayerID:      playerID,
			Name:          playerName(playerMap, playerID, ""),
			VictoryPoints: totalVps,
		})
	}

	slices.SortFunc(lifetimeVpsLeaderboard, func(a, b LifetimeVPsRow) int {
		return cmp.Or(
			cmp.Compare(b.VictoryPoints, a.VictoryPoints),
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.PlayerID, b.PlayerID),
		)
	})

	return lifetimeVpsLeaderboard
}

// BuildLifetimeVPs ranks players by their total VPs across all matches.
func BuildLifetimeVPs(results []MatchResult, players []Player) []LifetimeVPsRow {
	if len(results) == 0 {
		return []LifetimeVPsRow{}
	}

	lifetimePlayerVpsMap := buildLifetimePlayerVpsMap(results)
	return sortLifetimeVps(lifetimePlayerVpsMap, players)
}
