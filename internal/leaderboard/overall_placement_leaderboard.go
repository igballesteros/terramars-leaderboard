package leaderboard

import (
	"cmp"
	"slices"
)

type PlacementRow struct {
	PlayerID string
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
func sortPlacementGps(playerPlacementStatsMap map[string]PlacementStats, players []Player) []PlacementRow {
	placementLeaderboard := []PlacementRow{}
	playerMap := buildPlayerMap(players)

	for playerID, placementStats := range playerPlacementStatsMap {
		placementLeaderboard = append(placementLeaderboard, PlacementRow{
			PlayerID:       playerID,
			Name:           playerName(playerMap, playerID, ""),
			PlacementStats: placementStats,
		})
	}

	slices.SortFunc(placementLeaderboard, func(a, b PlacementRow) int {
		return cmp.Or(
			cmp.Compare(b.GamePoints, a.GamePoints),
			cmp.Compare(b.FirstPlaces, a.FirstPlaces),
			cmp.Compare(b.SecondPlaces, a.SecondPlaces),
			cmp.Compare(b.ThirdPlaces, a.ThirdPlaces),
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.PlayerID, b.PlayerID),
		)
	})
	return placementLeaderboard
}

// BuildPlacements ranks players by game points earned across all matches.
func BuildPlacements(results []MatchResult, players []Player) []PlacementRow {
	if len(results) == 0 {
		return []PlacementRow{}
	}

	return sortPlacementGps(buildPlayersPlacementMap(results), players)
}
