package web

import "terramars-leaderboard/internal/leaderboard"

type LifetimePlacementsPage struct {
	Title       string
	Date        string
	Leaderboard []leaderboard.PlacementRow
}

func buildLifetimePlacementPage(title string, date string, rows []leaderboard.PlacementRow) LifetimePlacementsPage {
	lifetimePlacementPage := LifetimePlacementsPage{Title: title, Date: date, Leaderboard: rows}
	return lifetimePlacementPage
}
