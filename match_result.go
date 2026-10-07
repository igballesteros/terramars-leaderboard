package main

type MatchResult struct {
	matchId       string
	playerId      string
	alias         string
	corporation   string
	placement     int
	victoryPoints int
	credits       int
	gamePoints    int // gamePoints = (TotalPlayers - Placement) * K
}
