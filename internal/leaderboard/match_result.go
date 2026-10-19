package leaderboard

type MatchResult struct {
	MatchID       string
	PlayerID      string
	Alias         string
	Corporation   string
	Placement     int
	VictoryPoints int
	Credits       int
	GamePoints    int // GamePoints = (TotalPlayers - Placement) * K
}
