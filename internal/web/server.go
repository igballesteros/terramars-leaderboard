package web

import (
	"net/http"

	"terramars-leaderboard/internal/leaderboard"
)

// Server holds everything the handlers need. main builds it and passes the
// data in, so the handlers don't care where the data comes from.
type Server struct {
	players []leaderboard.Player
	matches []leaderboard.Match
	results []leaderboard.MatchResult
}

func NewServer(players []leaderboard.Player, matches []leaderboard.Match, results []leaderboard.MatchResult) *Server {
	return &Server{players: players, matches: matches, results: results}
}

// Routes maps each URL to the handler that serves it.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.homePage)
	mux.HandleFunc("GET /latestmatch", s.latestMatchPage)
	mux.HandleFunc("GET /lifetimevps", s.lifetimeVpsPage)
	mux.HandleFunc("GET /lifetimeplacements", s.lifetimePlacementsPage)
	return mux
}
