package web

import "terramars-leaderboard/internal/leaderboard"

// PlayersPage is the data for players_page.tmpl: every player, A to Z.
type PlayersPage struct {
	Players []leaderboard.PlayerListRow
}
