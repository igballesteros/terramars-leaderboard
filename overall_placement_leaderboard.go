package main

import (
	"fmt"
	"slices"
)

type PlacementLeaderboardRow struct {
	PlayerId string
	Name string
	Placement int
	PlacementStats
}

type PlacementStats struct {
	GamePoints int
	FirstPlaces int
	SecondPlaces int
	ThirdPlaces int
}

func sortPlacementGps(playerPlacementStatsMap map[string]PlacementStats, players []Player) []PlacementLeaderboardRow {
	placementLeaderboard := []PlacementLeaderboardRow{}
	playerMap := make(map[string]Player)

	for _, player := range players {
		playerMap[player.PlayerId] = player
	}

	for playerId, placementStats := range(playerPlacementStatsMap) {
		placementLeaderboardRow := PlacementLeaderboardRow{}
		placementLeaderboardRow.PlayerId = playerId
		placementLeaderboardRow.GamePoints = placementStats.GamePoints
		placementLeaderboardRow.FirstPlaces = placementStats.FirstPlaces
		placementLeaderboardRow.SecondPlaces = placementStats.SecondPlaces
		placementLeaderboardRow.ThirdPlaces = placementStats.ThirdPlaces
		player, ok := playerMap[playerId]
		if !ok {
			continue
		}
		placementLeaderboardRow.PlayerId = playerId
		placementLeaderboardRow.Name = player.Name
		placementLeaderboard = append(placementLeaderboard, placementLeaderboardRow)
	}

	fmt.Println("placement gps:", placementLeaderboard)

	// golang slice: pointer, len, capacity

	// sort slice in ascending order depending on what the inner funciton returns
	// ascending rules: if a < b -> -1, a > b -> 1
	slices.SortFunc(placementLeaderboard, func(a, b PlacementLeaderboardRow) int {
		if a.GamePoints < b.GamePoints {
			return 1
		}
		if a.GamePoints > b.GamePoints {
			return -1
		}
		return 0
	})
	return placementLeaderboard
}
