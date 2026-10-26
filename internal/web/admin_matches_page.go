package web

import "terramars-leaderboard/internal/leaderboard"

// AdminMatchesPage is the data for admin_matches_page.tmpl: every match,
// newest first, each with Edit and Delete.
type AdminMatchesPage struct {
	Matches []leaderboard.MatchListRow
	Updated bool // show "Match updated." (after an edit)
	Deleted bool // show "Match deleted."
}
