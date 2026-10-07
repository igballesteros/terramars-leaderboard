package main

import (
	"cmp"
	"slices"
)

type LeaderboardRow struct {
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
			cmp.Compare(b.victoryPoints, a.victoryPoints),
			cmp.Compare(b.credits, a.credits),
			cmp.Compare(a.placement, b.placement),
			cmp.Compare(a.playerId, b.playerId),
		)
	})
	return sorted
}

func buildMatchLeaderboard(results []MatchResult, players []Player) []LeaderboardRow {
	if len(results) == 0 {
		return []LeaderboardRow{}
	}

	sorted := sortResultsVPs(results)
	playerMap := buildPlayerMap(players)

	matchLeaderboard := []LeaderboardRow{}

	for _, result := range sorted {
		matchLeaderboard = append(matchLeaderboard, LeaderboardRow{
			Name:          playerName(playerMap, result.playerId, result.alias),
			Alias:         result.alias,
			Corporation:   result.corporation,
			Placement:     result.placement,
			VictoryPoints: result.victoryPoints,
			Credits:       result.credits,
			GamePoints:    result.gamePoints,
		})
	}

	return matchLeaderboard
}
