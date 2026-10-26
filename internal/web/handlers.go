package web

import (
	"log"
	"net/http"
	"strconv"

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

// playersPage lists every player, each linking to their own page.
func (s *Server) playersPage(w http.ResponseWriter, r *http.Request) {
	data, ok := s.loadData(w, r)
	if !ok {
		return
	}

	page := PlayersPage{Players: leaderboard.BuildPlayerList(data.Results, data.Players)}
	render(w, http.StatusOK, "players_page.tmpl", page)
}

// playerPage shows one player: latest match, lifetime numbers and match
// history. The id comes from the URL, /players/{id}.
func (s *Server) playerPage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r) // e.g. /players/abc
		return
	}

	data, ok := s.loadData(w, r)
	if !ok {
		return
	}

	player, found := findPlayer(data.Players, id)
	if !found {
		http.NotFound(w, r)
		return
	}

	page := PlayerPage{
		Player:  player,
		Aliases: leaderboard.PlayerAliases(id, data.Results),
		Summary: leaderboard.BuildPlayerSummary(id, data.Results, data.Players),
		History: leaderboard.PlayerHistory(id, data.Matches, data.Results),
	}
	render(w, http.StatusOK, "player_page.tmpl", page)
}

func findPlayer(players []leaderboard.Player, id int64) (leaderboard.Player, bool) {
	for _, player := range players {
		if player.ID == id {
			return player, true
		}
	}
	return leaderboard.Player{}, false
}

// corporationsPage shows wins and VPs per corporation, across all matches.
func (s *Server) corporationsPage(w http.ResponseWriter, r *http.Request) {
	data, ok := s.loadData(w, r)
	if !ok {
		return
	}

	page := CorporationsPage{
		Wins: leaderboard.BuildCorporationWins(data.Results),
		VPs:  leaderboard.BuildCorporationVPs(data.Results),
	}
	render(w, http.StatusOK, "corporations_page.tmpl", page)
}
