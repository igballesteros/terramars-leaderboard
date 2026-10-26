package leaderboard

import (
	"slices"
	"testing"
)

func TestBuildCorporationWins(t *testing.T) {
	rowName := func(r CorporationRow) string { return r.Corporation }
	got := BuildCorporationWins(matchResults)

	// Four corporations won once each (A to Z), then the rest with 0 wins (A to Z).
	want := []string{
		"Credicor", "Phobolog", "Point Luna", "Tharsis Republic",
		"Ecoline", "Helion", "Interplanetary Cinematics", "Inventrix", "Mining Guild",
		"Saturn Systems", "Teractor", "Thorgate", "United Nations Mars Initiative", "Valley Trust", "Vitor",
	}
	if names := names(got, rowName); !slices.Equal(names, want) {
		t.Errorf("got  %v\nwant %v", names, want)
	}

	// Credicor: won match 1 (Saitama), 4th in match 3 (Uchiha).
	if got[0] != (CorporationRow{Corporation: "Credicor", Played: 2, Wins: 1, TotalVPs: 145, AverageVPs: 72.5}) {
		t.Errorf("Credicor row = %+v", got[0])
	}
}

func TestBuildCorporationVPs(t *testing.T) {
	rowName := func(r CorporationRow) string { return r.Corporation }
	got := BuildCorporationVPs(matchResults)

	want := []string{
		"Tharsis Republic",                   // 100 avg (1 match)
		"Thorgate",                           // 95 avg (2 matches)
		"Point Luna",                         // 88
		"Ecoline",                            // 83.7 (3 matches: 80, 85, 86)
		"Phobolog",                           // 79
		"Saturn Systems",                     // 78
		"Helion",                             // 75
		"Credicor",                           // 72.5
		"Mining Guild",                       // 70, same average and total as Valley Trust: name decides
		"Valley Trust",                       // 70
		"Interplanetary Cinematics", "Vitor", // 65
		"Inventrix",                      // 55
		"United Nations Mars Initiative", // 50
		"Teractor",                       // 48
	}
	if names := names(got, rowName); !slices.Equal(names, want) {
		t.Errorf("got  %v\nwant %v", names, want)
	}

	if got[3].Corporation != "Ecoline" || got[3].Played != 3 || got[3].TotalVPs != 251 {
		t.Errorf("Ecoline row = %+v, want 3 played and 251 total VPs", got[3])
	}
}

func TestCorporationStatsSkipEmpty(t *testing.T) {
	results := []MatchResult{
		{Corporation: "", VictoryPoints: 50, Placement: 1},
		{Corporation: "Helion", VictoryPoints: 40, Placement: 2},
	}
	got := BuildCorporationWins(results)
	if len(got) != 1 || got[0].Corporation != "Helion" {
		t.Errorf("got %+v, want only Helion", got)
	}
}

func TestCorporationStatsEmpty(t *testing.T) {
	if got := BuildCorporationVPs(nil); len(got) != 0 {
		t.Errorf("got %d rows, want 0", len(got))
	}
}
