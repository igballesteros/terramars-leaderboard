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
	mux.Handle("GET /static/", staticFiles())
	mux.HandleFunc("GET /players", s.playersPage)
	mux.HandleFunc("GET /players/{id}", s.playerPage)
	mux.HandleFunc("GET /corporations", s.corporationsPage)

	mux.HandleFunc("GET /admin/login", s.loginPage)
	mux.HandleFunc("POST /admin/login", s.login)
	mux.HandleFunc("POST /admin/logout", s.logout)

	// Admin pages: only for a logged-in admin.
	mux.HandleFunc("GET /admin/matches", s.requireAdmin(s.matchListPage))
	mux.HandleFunc("GET /admin/matches/new", s.requireAdmin(s.newMatchPage))
	mux.HandleFunc("POST /admin/matches", s.requireAdmin(s.createMatch))
	mux.HandleFunc("GET /admin/matches/{id}/edit", s.requireAdmin(s.editMatchPage))
	mux.HandleFunc("POST /admin/matches/{id}", s.requireAdmin(s.updateMatch))
	mux.HandleFunc("POST /admin/matches/{id}/delete", s.requireAdmin(s.deleteMatch))

	// Rejects POSTs sent by other websites (cross-site request forgery). It
	// looks at the Sec-Fetch-Site and Origin headers browsers add; GET
	// requests are always let through.
	return http.NewCrossOriginProtection().Handler(mux)
}
