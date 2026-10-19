package web

import (
	"net/http"

	"terramars-leaderboard/internal/store"
)

// Server holds everything the handlers need. main builds it and passes the
// store in, so the handlers don't care how or where the data is stored.
type Server struct {
	store *store.Store
}

func NewServer(st *store.Store) *Server {
	return &Server{store: st}
}

// Routes maps each URL to the handler that serves it.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.homePage)
	mux.HandleFunc("GET /latestmatch", s.latestMatchPage)
	mux.HandleFunc("GET /lifetimevps", s.lifetimeVpsPage)
	mux.HandleFunc("GET /lifetimeplacements", s.lifetimePlacementsPage)

	// Admin pages. Not protected yet: step 7 adds the login.
	mux.HandleFunc("GET /admin/matches/new", s.newMatchPage)
	mux.HandleFunc("POST /admin/matches", s.createMatch)
	return mux
}
