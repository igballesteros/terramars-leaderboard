package web

import (
	"context"
	"log"
	"net/http"
	"time"

	"terramars-leaderboard/internal/leaderboard"
)

// newMatchPage shows an empty add-match form.
func (s *Server) newMatchPage(w http.ResponseWriter, r *http.Request) {
	form := MatchForm{
		Date: time.Now().Format(time.DateOnly), // default to today
		Rows: make([]MatchFormRow, minPlayers), // start with 2 empty rows
	}
	saved := r.URL.Query().Get("saved") != ""

	s.renderMatchForm(w, r, http.StatusOK, form, nil, saved)
}

// createMatch handles the submitted form.
func (s *Server) createMatch(w http.ResponseWriter, r *http.Request) {
	form, err := readMatchForm(r)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	corporations, err := s.corporations(r.Context())
	if err != nil {
		log.Printf("load corporations: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	entries, problems := form.validate(corporations)
	if len(problems) > 0 {
		// Show the form again with what was typed and what's wrong.
		s.renderMatchForm(w, r, http.StatusUnprocessableEntity, form, problems, false)
		return
	}

	scoreEntries(entries)

	_, err = s.store.CreateMatch(r.Context(), form.Date, entries)
	if err != nil {
		log.Printf("create match: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Post/Redirect/Get: send the browser to a normal page, so refreshing it
	// doesn't submit the same match again.
	http.Redirect(w, r, "/admin/matches/new?saved=1", http.StatusSeeOther)
}

func (s *Server) renderMatchForm(w http.ResponseWriter, r *http.Request, status int, form MatchForm, problems []string, saved bool) {
	players, err := s.store.Players(r.Context())
	if err != nil {
		log.Printf("load players: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	corporations, err := s.corporations(r.Context())
	if err != nil {
		log.Printf("load corporations: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	page := AddMatchPage{
		Title:        "Add a match",
		Players:      players,
		Corporations: corporations,
		Form:         form,
		Problems:     problems,
		Saved:        saved,
		MinPlayers:   minPlayers,
		MaxPlayers:   maxPlayers,
	}
	render(w, status, "add_match_page.tmpl", page)
}

// corporations is the list the form suggests and accepts: the official
// corporations plus any already saved in a match.
func (s *Server) corporations(ctx context.Context) ([]string, error) {
	used, err := s.store.UsedCorporations(ctx)
	if err != nil {
		return nil, err
	}
	return leaderboard.Corporations(used), nil
}
