package web

import "terramars-leaderboard/internal/leaderboard"

// PlayerPage is the data for player_page.tmpl: one player's numbers.
type PlayerPage struct {
	Player  leaderboard.Player
	Aliases []string // most used first; empty if none
	Summary leaderboard.PlayerSummary
	History []leaderboard.PlayerMatchRow // newest first; empty if no matches yet
}

// LatestMatch is the player's most recent match (the first history row).
// The template only calls it when History isn't empty.
func (p PlayerPage) LatestMatch() leaderboard.PlayerMatchRow {
	return p.History[0]
}
