package main

type LatestMatchPage struct {
	Title       string
	Date        string
	Leaderboard []LeaderboardRow
}

func buildLatestMatchPage(title string, date string, leaderboard []LeaderboardRow) LatestMatchPage {
	latestMatchPage := LatestMatchPage{Title: title, Date: date, Leaderboard: leaderboard}
	return latestMatchPage
}
