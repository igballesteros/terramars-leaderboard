package main

type LifetimePlacementsPage struct {
	Title       string
	Date        string
	Leaderboard []PlacementLeaderboardRow
}

func buildLifetimePlacementPage(title string, date string, leaderboard []PlacementLeaderboardRow) LifetimePlacementsPage {
	lifetimePlacementPage := LifetimePlacementsPage{Title: title, Date: date, Leaderboard: leaderboard}
	return lifetimePlacementPage
}
