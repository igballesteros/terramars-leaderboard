package web

import "terramars-leaderboard/internal/leaderboard"

// HomePage is the data for home_page.tmpl: all three leaderboards on one page.
// The slices are empty when no match has been saved yet.
type HomePage struct {
	LatestMatchDate string
	LatestMatch     []leaderboard.MatchRow
	LifetimeVPs     []leaderboard.LifetimeVPsRow
	Placements      []leaderboard.PlacementRow
}
