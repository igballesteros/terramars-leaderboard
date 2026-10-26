package web

import "terramars-leaderboard/internal/leaderboard"

// CorporationsPage is the data for corporations_page.tmpl. Both lists hold
// the same corporations, sorted two ways.
type CorporationsPage struct {
	Wins []leaderboard.CorporationRow // most wins first
	VPs  []leaderboard.CorporationRow // highest average VPs first
}

// TopWins is the most wins any corporation has. Every corporation with that
// many is shown in gold, so a tie for the lead doesn't look like one winner.
func (p CorporationsPage) TopWins() int {
	if len(p.Wins) == 0 {
		return 0
	}
	return p.Wins[0].Wins // Wins is sorted most wins first
}
