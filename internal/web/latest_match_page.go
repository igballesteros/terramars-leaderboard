package web

import "terramars-leaderboard/internal/leaderboard"

type LatestMatchPage struct {
	Title       string
	Date        string
	Leaderboard []leaderboard.MatchRow
}

func buildLatestMatchPage(title string, date string, rows []leaderboard.MatchRow) LatestMatchPage {
	latestMatchPage := LatestMatchPage{Title: title, Date: date, Leaderboard: rows}
	return latestMatchPage
}
