package main

func fetchMatchResults(matchId string, results []MatchResult) []MatchResult {
	if len(results) == 0 {
		return []MatchResult{}
	}

	var matchResults = []MatchResult{}

	for _, result := range results {
		if result.matchId == matchId {
			matchResults = append(matchResults, result)
		}
	}

	if len(matchResults) == 0 {
		return []MatchResult{}
	}

	return matchResults
}

func fetchLatestMatch(matches []Match) (Match, bool) {
	if len(matches) == 0 {
		return Match{}, false
	}

	var latestMatch = matches[0]

	for _, match := range matches[1:] {
		if match.datePlayed > latestMatch.datePlayed {
			latestMatch = match
		}
	}

	return latestMatch, true
}

func buildLifetimePlayerVpsMap(results []MatchResult) map[string]int {

	lifetimePlayerVpsMap := make(map[string]int)

	for _, result := range results {
		lifetimePlayerVpsMap[result.playerId] += result.victoryPoints
	}

	return lifetimePlayerVpsMap
}

func buildPlayersPlacementMap(results []MatchResult) map[string]PlacementStats {

	playerPlacementStatsMap := make(map[string]PlacementStats)

	for _, result := range results {
		stats := playerPlacementStatsMap[result.playerId]
		stats.GamePoints += result.gamePoints
		if result.placement == 1 {
			stats.FirstPlaces++
		}
		if result.placement == 2 {
			stats.SecondPlaces++
		}
		if result.placement == 3 {
			stats.ThirdPlaces++
		}

		playerPlacementStatsMap[result.playerId] = stats
	}

	return playerPlacementStatsMap
}

// latestMatchDate is the date the lifetime leaderboards are up to date with.
func latestMatchDate(matches []Match) string {
	latestMatch, ok := fetchLatestMatch(matches)
	if !ok {
		return ""
	}
	return latestMatch.datePlayed
}
