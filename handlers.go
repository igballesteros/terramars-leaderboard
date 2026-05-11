package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

func homePage(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintf(w, "Terraforming Mars Leaderboards!\n")
}

func lifetimeVpsPage(w http.ResponseWriter, _ *http.Request) {

	var tmplFile= "lifetime_vps_page.tmpl"

	lifetimeVpsLeaderboard := buildLifetimeVpsLeaderboard(matchResults, players)
	if len(lifetimeVpsLeaderboard) == 0 {
		http.Error(w, "No results found for latest match", http.StatusNotFound)
		return
	}

	lifetimeVpsPage := buildLifetimeVpsPage("Lifetime Vps Leaderboard", "todays date", lifetimeVpsLeaderboard)

	tmpl, err := template.New(tmplFile).ParseFiles(tmplFile)
	if err != nil {
		log.Printf("Template parse error %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, lifetimeVpsPage)
	if err != nil {
		log.Printf("template execute error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func latestMatchPage(w http.ResponseWriter, _ *http.Request) {

	var tmplFile = "latest_match_page.tmpl"

	latestMatch, ok := fetchLatestMatch(matches)
	if !ok {
		http.Error(w, "No matches available", http.StatusNotFound)
		return
	}

	latestMatchDate := latestMatch.datePlayed

	latestMatchResults := fetchMatchResults(latestMatch.matchId, matchResults)
	if len(latestMatchResults) == 0 {
		http.Error(w, "No results found for latest match", http.StatusNotFound)
		return
	}
	
	matchLeaderboard := buildMatchLeaderboard(latestMatchResults, players)
	if len(matchLeaderboard) == 0 {
		http.Error(w, "No results found for latest match", http.StatusNotFound)
		return
	}
	
	latestMatchPage := buildLatestMatchPage("Latest Match Played", latestMatchDate, matchLeaderboard)

	tmpl, err := template.New(tmplFile).ParseFiles(tmplFile)
	if err != nil {
		log.Printf("Template parse error %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, latestMatchPage)
	if err != nil {
		log.Printf("template execute error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func lifetimePlacementsPage(w http.ResponseWriter, _ *http.Request) {
	var tmplFile = "lifetime_placements_page.tmpl"

	playersPlacementMap := buildPlayersPlacementMap(matchResults)
	if len(playersPlacementMap) == 0{
		http.Error(w, "No placement data found", http.StatusNotFound)
		return
	}

	lifetimePlacementsLeaderboard := sortPlacementGps(playersPlacementMap, players)
	if len(lifetimePlacementsLeaderboard) == 0 {
		http.Error(w, "No results found for latest match", http.StatusNotFound)
		return
	}

	lifetimePlacementsLeaderboardPage := buildLifetimePlacementPage("Overall Placements Leaderboard", "Todays date", lifetimePlacementsLeaderboard) 

	tmpl, err := template.New(tmplFile).ParseFiles(tmplFile) 
	if err != nil {
		log.Printf("Template parse error %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	

	err = tmpl.Execute(w, lifetimePlacementsLeaderboardPage)
	if err != nil {
		log.Printf("template execute error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}