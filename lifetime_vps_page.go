package main

type LifetimeVpsPage struct {
	Title       string
	Date        string
	Leaderboard []LifetimeVpsLeaderboardRow
}

func buildLifetimeVpsPage(title string, date string, leaderboard []LifetimeVpsLeaderboardRow) LifetimeVpsPage {
	lifetimeVpsPage := LifetimeVpsPage{Title: title, Date: date, Leaderboard: leaderboard}
	return lifetimeVpsPage
}
