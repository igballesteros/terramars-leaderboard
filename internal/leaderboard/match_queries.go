package leaderboard

// ResultsForMatch returns the results that belong to matchID.
func ResultsForMatch(matchID int64, results []MatchResult) []MatchResult {
	matchResults := []MatchResult{}

	for _, result := range results {
		if result.MatchID == matchID {
			matchResults = append(matchResults, result)
		}
	}

	return matchResults
}

// LatestMatch returns the most recently played match, or false if there are none.
func LatestMatch(matches []Match) (Match, bool) {
	if len(matches) == 0 {
		return Match{}, false
	}

	var latestMatch = matches[0]

	for _, match := range matches[1:] {
		if match.DatePlayed > latestMatch.DatePlayed {
			latestMatch = match
		}
	}

	return latestMatch, true
}

// LatestMatchDate is the date the lifetime leaderboards are up to date with.
func LatestMatchDate(matches []Match) string {
	latestMatch, ok := LatestMatch(matches)
	if !ok {
		return ""
	}
	return latestMatch.DatePlayed
}

func buildLifetimePlayerVpsMap(results []MatchResult) map[int64]int {
	lifetimePlayerVpsMap := make(map[int64]int)

	for _, result := range results {
		lifetimePlayerVpsMap[result.PlayerID] += result.VictoryPoints
	}

	return lifetimePlayerVpsMap
}

func buildPlayersPlacementMap(results []MatchResult) map[int64]PlacementStats {
	playerPlacementStatsMap := make(map[int64]PlacementStats)

	for _, result := range results {
		stats := playerPlacementStatsMap[result.PlayerID]
		stats.GamePoints += result.GamePoints
		if result.Placement == 1 {
			stats.FirstPlaces++
		}
		if result.Placement == 2 {
			stats.SecondPlaces++
		}
		if result.Placement == 3 {
			stats.ThirdPlaces++
		}

		playerPlacementStatsMap[result.PlayerID] = stats
	}

	return playerPlacementStatsMap
}
