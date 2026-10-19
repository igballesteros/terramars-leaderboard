package web

import (
	"fmt"
	"net/http"

	"terramars-leaderboard/internal/leaderboard"
)

func (s *Server) homePage(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintf(w, "Terraforming Mars Leaderboards!\n")
}

func (s *Server) lifetimeVpsPage(w http.ResponseWriter, _ *http.Request) {
	lifetimeVpsLeaderboard := leaderboard.BuildLifetimeVPs(s.results, s.players)
	if len(lifetimeVpsLeaderboard) == 0 {
		http.Error(w, "No match results available", http.StatusNotFound)
		return
	}

	page := buildLifetimeVpsPage("Lifetime VPs Leaderboard", leaderboard.LatestMatchDate(s.matches), lifetimeVpsLeaderboard)
	render(w, "lifetime_vps_page.tmpl", page)
}

func (s *Server) latestMatchPage(w http.ResponseWriter, _ *http.Request) {
	latestMatch, ok := leaderboard.LatestMatch(s.matches)
	if !ok {
		http.Error(w, "No matches available", http.StatusNotFound)
		return
	}

	latestMatchResults := leaderboard.ResultsForMatch(latestMatch.ID, s.results)
	if len(latestMatchResults) == 0 {
		http.Error(w, "No results found for latest match", http.StatusNotFound)
		return
	}

	matchLeaderboard := leaderboard.BuildMatch(latestMatchResults, s.players)

	page := buildLatestMatchPage("Latest Match Played", latestMatch.DatePlayed, matchLeaderboard)
	render(w, "latest_match_page.tmpl", page)
}

func (s *Server) lifetimePlacementsPage(w http.ResponseWriter, _ *http.Request) {
	lifetimePlacementsLeaderboard := leaderboard.BuildPlacements(s.results, s.players)
	if len(lifetimePlacementsLeaderboard) == 0 {
		http.Error(w, "No match results available", http.StatusNotFound)
		return
	}

	page := buildLifetimePlacementPage("Overall Placements Leaderboard", leaderboard.LatestMatchDate(s.matches), lifetimePlacementsLeaderboard)
	render(w, "lifetime_placements_page.tmpl", page)
}
