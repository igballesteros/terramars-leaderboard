package main

import (
	"cmp"
	"slices"
)

type PlacementLeaderboardRow struct {
	PlayerId string
	Name     string
	PlacementStats
}

type PlacementStats struct {
	GamePoints   int
	FirstPlaces  int
	SecondPlaces int
	ThirdPlaces  int
}

// sortPlacementGps orders players by game points, then first, second and third
// places (all high to low), then name (A to Z), then player id.
func sortPlacementGps(playerPlacementStatsMap map[string]PlacementStats, players []Player) []PlacementLeaderboardRow {
	placementLeaderboard := []PlacementLeaderboardRow{}
	playerMap := buildPlayerMap(players)

	for playerId, placementStats := range playerPlacementStatsMap {
		placementLeaderboard = append(placementLeaderboard, PlacementLeaderboardRow{
			PlayerId:       playerId,
			Name:           playerName(playerMap, playerId, ""),
			PlacementStats: placementStats,
		})
	}

	slices.SortFunc(placementLeaderboard, func(a, b PlacementLeaderboardRow) int {
		return cmp.Or(
			cmp.Compare(b.GamePoints, a.GamePoints),
			cmp.Compare(b.FirstPlaces, a.FirstPlaces),
			cmp.Compare(b.SecondPlaces, a.SecondPlaces),
			cmp.Compare(b.ThirdPlaces, a.ThirdPlaces),
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.PlayerId, b.PlayerId),
		)
	})
	return placementLeaderboard
}
