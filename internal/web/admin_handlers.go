package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"terramars-leaderboard/internal/leaderboard"
	"terramars-leaderboard/internal/store"
)

// matchFormSettings is what differs between the add and the edit form.
type matchFormSettings struct {
	Title       string
	Action      string // where the form posts
	SubmitLabel string
}

var addMatchSettings = matchFormSettings{
	Title:       "Add a match",
	Action:      "/admin/matches",
	SubmitLabel: "Save match",
}

func editMatchSettings(matchID int64) matchFormSettings {
	return matchFormSettings{
		Title:       "Edit match",
		Action:      fmt.Sprintf("/admin/matches/%d", matchID),
		SubmitLabel: "Save changes",
	}
}

// newMatchPage shows an empty add-match form.
func (s *Server) newMatchPage(w http.ResponseWriter, r *http.Request) {
	form := MatchForm{
		Date: time.Now().Format(time.DateOnly), // default to today
		Rows: make([]MatchFormRow, minPlayers), // start with 2 empty rows
	}
	saved := r.URL.Query().Get("saved") != ""

	s.renderMatchForm(w, r, http.StatusOK, addMatchSettings, form, nil, saved)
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
		s.renderMatchForm(w, r, http.StatusUnprocessableEntity, addMatchSettings, form, problems, false)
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

func (s *Server) renderMatchForm(w http.ResponseWriter, r *http.Request, status int, settings matchFormSettings, form MatchForm, problems []string, saved bool) {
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
		Title:        settings.Title,
		Action:       settings.Action,
		SubmitLabel:  settings.SubmitLabel,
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

// matchListPage lists every match, newest first, with Edit and Delete.
func (s *Server) matchListPage(w http.ResponseWriter, r *http.Request) {
	data, ok := s.loadData(w, r)
	if !ok {
		return
	}

	page := AdminMatchesPage{
		Matches: leaderboard.BuildMatchList(data.Matches, data.Results, data.Players),
		Updated: r.URL.Query().Get("updated") != "",
		Deleted: r.URL.Query().Get("deleted") != "",
	}
	render(w, http.StatusOK, "admin_matches_page.tmpl", page)
}

// editMatchPage shows the match form filled in with a saved match.
func (s *Server) editMatchPage(w http.ResponseWriter, r *http.Request) {
	matchID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	data, ok := s.loadData(w, r)
	if !ok {
		return
	}

	form, found := savedMatchForm(data, matchID)
	if !found {
		http.NotFound(w, r)
		return
	}

	s.renderMatchForm(w, r, http.StatusOK, editMatchSettings(matchID), form, nil, false)
}

// savedMatchForm turns a saved match back into form values, one row per
// player in finishing order. It reports false if there is no such match.
func savedMatchForm(data store.Data, matchID int64) (MatchForm, bool) {
	for _, match := range data.Matches {
		if match.ID != matchID {
			continue
		}

		form := MatchForm{Date: match.DatePlayed}
		results := leaderboard.ResultsForMatch(matchID, data.Results)
		for _, row := range leaderboard.BuildMatch(results, data.Players) {
			form.Rows = append(form.Rows, MatchFormRow{
				Player:      row.Name,
				Alias:       row.Alias,
				Corporation: row.Corporation,
				VPs:         strconv.Itoa(row.VictoryPoints),
				Credits:     strconv.Itoa(row.Credits),
			})
		}
		return form, true
	}
	return MatchForm{}, false
}

// updateMatch handles the submitted edit form: same checks and scoring as
// adding a match, then the saved match is replaced.
func (s *Server) updateMatch(w http.ResponseWriter, r *http.Request) {
	matchID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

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
		s.renderMatchForm(w, r, http.StatusUnprocessableEntity, editMatchSettings(matchID), form, problems, false)
		return
	}

	scoreEntries(entries)

	err = s.store.UpdateMatch(r.Context(), matchID, form.Date, entries)
	if errors.Is(err, store.ErrMatchNotFound) {
		http.NotFound(w, r) // deleted in another tab, for example
		return
	}
	if err != nil {
		log.Printf("update match %d: %v", matchID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin/matches?updated=1", http.StatusSeeOther)
}

// deleteMatch removes a match and its results.
func (s *Server) deleteMatch(w http.ResponseWriter, r *http.Request) {
	matchID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	err = s.store.DeleteMatch(r.Context(), matchID)
	if errors.Is(err, store.ErrMatchNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("delete match %d: %v", matchID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin/matches?deleted=1", http.StatusSeeOther)
}
