package web

import (
	"log"
	"net/http"

	"terramars-leaderboard/internal/leaderboard"
	"terramars-leaderboard/internal/store"
)

// homePage shows the latest match and both lifetime leaderboards. With no
// matches saved yet it still answers 200, with a "no matches" message.
func (s *Server) homePage(w http.ResponseWriter, r *http.Request) {
	data, ok := s.loadData(w, r)
	if !ok {
		return
	}

	page := HomePage{
		LifetimeVPs: leaderboard.BuildLifetimeVPs(data.Results, data.Players),
		Placements:  leaderboard.BuildPlacements(data.Results, data.Players),
	}

	latestMatch, ok := leaderboard.LatestMatch(data.Matches)
	if ok {
		page.LatestMatchDate = latestMatch.DatePlayed
		latestResults := leaderboard.ResultsForMatch(latestMatch.ID, data.Results)
		page.LatestMatch = leaderboard.BuildMatch(latestResults, data.Players)
	}

	render(w, http.StatusOK, "home_page.tmpl", page)
}

// loadData reads fresh data from the store for this request. If that fails it
// sends a 500 and returns false, and the handler should stop.
func (s *Server) loadData(w http.ResponseWriter, r *http.Request) (store.Data, bool) {
	data, err := s.store.LoadAll(r.Context())
	if err != nil {
		log.Printf("load data: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return store.Data{}, false
	}
	return data, true
}
