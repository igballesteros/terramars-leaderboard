package main

import (
	"fmt"
	"slices"
)

type LeaderboardRow struct {
	Name string
	Alias string
	Corporation string
	Placement int
	VictoryPoints int
	Credits int
	GamePoints int
}

func sortResultsVPs(results []MatchResult) []MatchResult {
	// golang slice: pointer, len, capacity

	// sort slice in ascending order depending on what the inner funciton returns
	// ascending rules: if a < b -> -1, a > b -> 1

	slices.SortFunc(results, func(a, b MatchResult) int {
		if a.victoryPoints < b.victoryPoints {
			return 1
		}
		if a.victoryPoints > b.victoryPoints {
			return -1
		}

		if a.credits < b.credits {
			return 1
		}
		if a. credits > b.credits {
			return -1
		}
		return 0
	})
	return results
}

func buildMatchLeaderboard(results []MatchResult, players []Player) []LeaderboardRow {
	if len(results) == 0 {
		return []LeaderboardRow{}
	}

	sorted := sortResultsVPs(results)
	
	matchLeaderboard := []LeaderboardRow{}

	playerMap := make(map[string]Player)

	for _, player := range players {
		playerMap[player.PlayerId] = player
	}

	for _, result := range(sorted) {
		var leaderboardRow = LeaderboardRow{}

		player, ok := playerMap[result.playerId]
		if !ok {
			fmt.Printf("Player id %s does not exist\n", result.playerId)
		}
		leaderboardRow.Name = player.Name
		leaderboardRow.Alias = result.alias
		leaderboardRow.Corporation = result.corporation
		leaderboardRow.Placement = result.placement
		leaderboardRow.VictoryPoints = result.victoryPoints
		leaderboardRow.Credits = result.credits
		leaderboardRow.GamePoints = result.gamePoints
		matchLeaderboard = append(matchLeaderboard, leaderboardRow)
	}

	return matchLeaderboard
}