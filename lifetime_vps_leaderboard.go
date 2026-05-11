package main

import (
	"fmt"
	"slices"
)

type LifetimeVpsLeaderboardRow struct {
	PlayerId string
	Name string
	VictoryPoints int
	GamePoints int
}

func sortLifetimeVps(lifetimeVpsMap map[string]int, players []Player) []LifetimeVpsLeaderboardRow {
	lifetimeVpsLeaderboard := []LifetimeVpsLeaderboardRow{}
	playerMap := make(map[string]Player)

	for _, player := range players {
		playerMap[player.PlayerId] = player
	}

	for playerId, totalVps := range(lifetimeVpsMap) {
		lifetimeVpsRow := LifetimeVpsLeaderboardRow{}
		lifetimeVpsRow.PlayerId = playerId
		lifetimeVpsRow.VictoryPoints = totalVps
		player, ok := playerMap[playerId]
		if !ok {
			continue
		}
		
		lifetimeVpsRow.Name = player.Name
		lifetimeVpsLeaderboard = append(lifetimeVpsLeaderboard, lifetimeVpsRow)
	}

	fmt.Println(lifetimeVpsLeaderboard)

	slices.SortFunc(lifetimeVpsLeaderboard, func(a, b LifetimeVpsLeaderboardRow) int {
		if a.VictoryPoints < b.VictoryPoints {
			return 1
		}
		if a.VictoryPoints > b.VictoryPoints {
			return -1
		}
		if a.Name < b.Name {
			return 1
		}
		if a.Name > b.Name {
			return -1
		}
		if a.PlayerId < b.PlayerId {
			return 1
		}
		if a.PlayerId > b.PlayerId {
			return -1
		}
		return 0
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