package leaderboard

import (
	"cmp"
	"slices"
	"strings"
)

// PlayerListRow is one player on the players page.
type PlayerListRow struct {
	PlayerID      int64
	Name          string
	MatchesPlayed int
	VictoryPoints int
	GamePoints    int
	Aliases       string // aliases used, most used first, joined by ", "
}

// BuildPlayerList lists every player with their lifetime totals, sorted by
// name (A to Z), then player id. Players with no matches are included.
func BuildPlayerList(results []MatchResult, players []Player) []PlayerListRow {
	rows := []PlayerListRow{}

	for _, player := range players {
		row := PlayerListRow{PlayerID: player.ID, Name: player.Name}
		for _, result := range results {
			if result.PlayerID == player.ID {
				row.MatchesPlayed++
				row.VictoryPoints += result.VictoryPoints
				row.GamePoints += result.GamePoints
			}
		}
		row.Aliases = strings.Join(PlayerAliases(player.ID, results), ", ")
		rows = append(rows, row)
	}

	slices.SortFunc(rows, func(a, b PlayerListRow) int {
		return cmp.Or(
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.PlayerID, b.PlayerID),
		)
	})
	return rows
}

// PlayerMatchRow is one match in a player's history.
type PlayerMatchRow struct {
	MatchID       int64
	DatePlayed    string
	Players       int // how many people played that match
	Alias         string
	Corporation   string
	Placement     int
	VictoryPoints int
	Credits       int
	GamePoints    int
}

// PlayerHistory returns every match playerID played, newest first (by date,
// then by match id for two matches on the same day).
func PlayerHistory(playerID int64, matches []Match, results []MatchResult) []PlayerMatchRow {
	dates := make(map[int64]string)
	for _, match := range matches {
		dates[match.ID] = match.DatePlayed
	}

	playersPerMatch := make(map[int64]int)
	for _, result := range results {
		playersPerMatch[result.MatchID]++
	}

	history := []PlayerMatchRow{}
	for _, result := range results {
		if result.PlayerID != playerID {
			continue
		}
		history = append(history, PlayerMatchRow{
			MatchID:       result.MatchID,
			DatePlayed:    dates[result.MatchID],
			Players:       playersPerMatch[result.MatchID],
			Alias:         result.Alias,
			Corporation:   result.Corporation,
			Placement:     result.Placement,
			VictoryPoints: result.VictoryPoints,
			Credits:       result.Credits,
			GamePoints:    result.GamePoints,
		})
	}

	slices.SortFunc(history, func(a, b PlayerMatchRow) int {
		return cmp.Or(
			cmp.Compare(b.DatePlayed, a.DatePlayed),
			cmp.Compare(b.MatchID, a.MatchID),
		)
	})
	return history
}

// PlayerSummary is a player's lifetime numbers, plus where they stand on the
// two lifetime leaderboards (1 = top). A rank of 0 means no matches yet.
type PlayerSummary struct {
	MatchesPlayed  int
	VictoryPoints  int
	VPsRank        int
	PlacementStats // game points and 1st/2nd/3rd places
	PlacementsRank int
}

// BuildPlayerSummary works out playerID's lifetime numbers. The ranks are the
// player's row number on the home page's lifetime tables.
func BuildPlayerSummary(playerID int64, results []MatchResult, players []Player) PlayerSummary {
	summary := PlayerSummary{}

	for _, result := range results {
		if result.PlayerID == playerID {
			summary.MatchesPlayed++
		}
	}

	for i, row := range BuildLifetimeVPs(results, players) {
		if row.PlayerID == playerID {
			summary.VictoryPoints = row.VictoryPoints
			summary.VPsRank = i + 1
		}
	}

	for i, row := range BuildPlacements(results, players) {
		if row.PlayerID == playerID {
			summary.PlacementStats = row.PlacementStats
			summary.PlacementsRank = i + 1
		}
	}

	return summary
}

// PlayerAliases returns the aliases playerID has played under, most used
// first, then A to Z. Empty aliases are skipped.
func PlayerAliases(playerID int64, results []MatchResult) []string {
	timesUsed := make(map[string]int)
	for _, result := range results {
		if result.PlayerID == playerID && result.Alias != "" {
			timesUsed[result.Alias]++
		}
	}

	aliases := []string{}
	for alias := range timesUsed {
		aliases = append(aliases, alias)
	}

	slices.SortFunc(aliases, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(timesUsed[b], timesUsed[a]),
			cmp.Compare(a, b),
		)
	})
	return aliases
}
