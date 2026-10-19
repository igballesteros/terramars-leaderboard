package web

import "terramars-leaderboard/internal/leaderboard"

type LifetimeVpsPage struct {
	Title       string
	Date        string
	Leaderboard []leaderboard.LifetimeVPsRow
}

func buildLifetimeVpsPage(title string, date string, rows []leaderboard.LifetimeVPsRow) LifetimeVpsPage {
	lifetimeVpsPage := LifetimeVpsPage{Title: title, Date: date, Leaderboard: rows}
	return lifetimeVpsPage
}
