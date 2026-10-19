package leaderboard

type MatchResult struct {
	MatchID       int64
	PlayerID      int64
	Alias         string
	Corporation   string
	Placement     int
	VictoryPoints int
	Credits       int
	GamePoints    int // GamePoints = (TotalPlayers - Placement) * K
}
