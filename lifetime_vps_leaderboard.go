package main

import (
	"cmp"
	"slices"
)

type LifetimeVpsLeaderboardRow struct {
	PlayerId      string
	Name          string
	VictoryPoints int
}

// sortLifetimeVps orders players by total VPs (high to low), then name (A to Z),
// then player id.
func sortLifetimeVps(lifetimeVpsMap map[string]int, players []Player) []LifetimeVpsLeaderboardRow {
	lifetimeVpsLeaderboard := []LifetimeVpsLeaderboardRow{}
	playerMap := buildPlayerMap(players)

	for playerId, totalVps := range lifetimeVpsMap {
		lifetimeVpsLeaderboard = append(lifetimeVpsLeaderboard, LifetimeVpsLeaderboardRow{
			PlayerId:      playerId,
			Name:          playerName(playerMap, playerId, ""),
			VictoryPoints: totalVps,
		})
	}

	slices.SortFunc(lifetimeVpsLeaderboard, func(a, b LifetimeVpsLeaderboardRow) int {
		return cmp.Or(
			cmp.Compare(b.VictoryPoints, a.VictoryPoints),
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.PlayerId, b.PlayerId),
		)
	})

	return lifetimeVpsLeaderboard
}

func buildLifetimeVpsLeaderboard(results []MatchResult, players []Player) []LifetimeVpsLeaderboardRow {
	if len(results) == 0 {
		return []LifetimeVpsLeaderboardRow{}
	}

	lifetimePlayerVpsMap := buildLifetimePlayerVpsMap(results)
	lifetimeVpsLeaderboard := sortLifetimeVps(lifetimePlayerVpsMap, players)

	return lifetimeVpsLeaderboard
}
