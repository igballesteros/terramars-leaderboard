package web

import "terramars-leaderboard/internal/leaderboard"

// AddMatchPage is the data for add_match_page.tmpl.
type AddMatchPage struct {
	Title        string
	Players      []leaderboard.Player // suggestions for the player name inputs
	Corporations []string             // suggestions for the corporation inputs
	Form         MatchForm
	Problems     []string
	Saved        bool
	MinPlayers   int
	MaxPlayers   int
}

// BlankRow is used by the template for the hidden row that "Add player" copies.
func (AddMatchPage) BlankRow() MatchFormRow {
	return MatchFormRow{}
}
