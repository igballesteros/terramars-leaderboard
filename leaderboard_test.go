package main

import (
	"slices"
	"testing"
)

func names[T any](rows []T, name func(T) string) []string {
	out := []string{}
	for _, row := range rows {
		out = append(out, name(row))
	}
	return out
}

func TestFetchLatestMatch(t *testing.T) {
	tests := []struct {
		name    string
		matches []Match
		wantId  string
		wantOk  bool
	}{
		{"no matches", []Match{}, "", false},
		{"mock data", matches, "004", true},
		{"unordered input", []Match{
			{matchId: "a", datePlayed: "20260202"},
			{matchId: "b", datePlayed: "20260505"},
			{matchId: "c", datePlayed: "20260101"},
		}, "b", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := fetchLatestMatch(tt.matches)
			if ok != tt.wantOk || got.matchId != tt.wantId {
				t.Errorf("got (%q, %v), want (%q, %v)", got.matchId, ok, tt.wantId, tt.wantOk)
			}
		})
	}
}

func TestFetchMatchResults(t *testing.T) {
	tests := []struct {
		matchId string
		want    int
	}{
		{"001", 5},
		{"004", 5},
		{"999", 0},
	}

	for _, tt := range tests {
		t.Run(tt.matchId, func(t *testing.T) {
			got := fetchMatchResults(tt.matchId, matchResults)
			if len(got) != tt.want {
				t.Fatalf("got %d results, want %d", len(got), tt.want)
			}
			for _, result := range got {
				if result.matchId != tt.matchId {
					t.Errorf("got result for match %q", result.matchId)
				}
			}
		})
	}
}

func TestBuildMatchLeaderboard(t *testing.T) {
	rowName := func(r LeaderboardRow) string { return r.Name }

	tests := []struct {
		name    string
		results []MatchResult
		players []Player
		want    []string
	}{
		{
			name:    "mock latest match",
			results: fetchMatchResults("004", matchResults),
			players: players,
			want:    []string{"Uchiha", "Niejo", "Fsdiaz", "Saitama", "Karaguro"},
		},
		{
			name:    "equal VPs broken by credits",
			results: fetchMatchResults("002", matchResults),
			players: players,
			want:    []string{"Uchiha", "Niejo", "Karaguro", "Saitama", "Fsdiaz"},
		},
		{
			name: "equal VPs and credits broken by placement",
			results: []MatchResult{
				{matchId: "x", playerId: "002", placement: 2, victoryPoints: 50, credits: 10},
				{matchId: "x", playerId: "001", placement: 1, victoryPoints: 50, credits: 10},
			},
			players: players,
			want:    []string{"Saitama", "Karaguro"},
		},
		{
			name: "unknown player falls back to alias, then id",
			results: []MatchResult{
				{matchId: "x", playerId: "900", alias: "Guest", victoryPoints: 60},
				{matchId: "x", playerId: "901", victoryPoints: 50},
			},
			players: players,
			want:    []string{"Guest", "Player 901"},
		},
		{
			name:    "no results",
			results: []MatchResult{},
			players: players,
			want:    []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := names(buildMatchLeaderboard(tt.results, tt.players), rowName)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildMatchLeaderboardDoesNotMutateInput(t *testing.T) {
	results := []MatchResult{
		{matchId: "x", playerId: "001", victoryPoints: 10},
		{matchId: "x", playerId: "002", victoryPoints: 20},
	}

	buildMatchLeaderboard(results, players)

	if results[0].playerId != "001" {
		t.Errorf("input slice was reordered")
	}
}

func TestBuildLifetimeVpsLeaderboard(t *testing.T) {
	type row struct {
		Name string
		VPs  int
	}
	toRows := func(rows []LifetimeVpsLeaderboardRow) []row {
		out := []row{}
		for _, r := range rows {
			out = append(out, row{r.Name, r.VictoryPoints})
		}
		return out
	}

	tests := []struct {
		name    string
		results []MatchResult
		want    []row
	}{
		{
			name:    "mock data",
			results: matchResults,
			want: []row{
				{"Niejo", 345}, {"Uchiha", 323}, {"Fsdiaz", 289}, {"Karaguro", 288}, {"Saitama", 263},
			},
		},
		{
			name: "equal VPs sorted by name A to Z",
			results: []MatchResult{
				{playerId: "003", victoryPoints: 50},
				{playerId: "001", victoryPoints: 50},
				{playerId: "002", victoryPoints: 50},
			},
			want: []row{{"Karaguro", 50}, {"Saitama", 50}, {"Uchiha", 50}},
		},
		{
			name: "unknown player is kept",
			results: []MatchResult{
				{playerId: "001", victoryPoints: 40},
				{playerId: "900", victoryPoints: 70},
			},
			want: []row{{"Player 900", 70}, {"Saitama", 40}},
		},
		{
			name:    "no results",
			results: []MatchResult{},
			want:    []row{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toRows(buildLifetimeVpsLeaderboard(tt.results, players))
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildPlayersPlacementMap(t *testing.T) {
	got := buildPlayersPlacementMap(matchResults)

	want := map[string]PlacementStats{
		"001": {GamePoints: 18, FirstPlaces: 1, SecondPlaces: 0, ThirdPlaces: 0},
		"002": {GamePoints: 21, FirstPlaces: 0, SecondPlaces: 1, ThirdPlaces: 2},
		"003": {GamePoints: 33, FirstPlaces: 2, SecondPlaces: 0, ThirdPlaces: 1},
		"004": {GamePoints: 30, FirstPlaces: 0, SecondPlaces: 3, ThirdPlaces: 0},
		"005": {GamePoints: 18, FirstPlaces: 1, SecondPlaces: 0, ThirdPlaces: 1},
	}

	if len(got) != len(want) {
		t.Fatalf("got %d players, want %d", len(got), len(want))
	}
	for id, stats := range want {
		if got[id] != stats {
			t.Errorf("player %s: got %+v, want %+v", id, got[id], stats)
		}
	}
}

func TestSortPlacementGps(t *testing.T) {
	rowName := func(r PlacementLeaderboardRow) string { return r.Name }

	tests := []struct {
		name  string
		stats map[string]PlacementStats
		want  []string
	}{
		{
			// Saitama and Fsdiaz tie on 18 game points and 1 first place;
			// Fsdiaz has a third place, so Fsdiaz ranks higher.
			name:  "mock data",
			stats: buildPlayersPlacementMap(matchResults),
			want:  []string{"Uchiha", "Niejo", "Karaguro", "Fsdiaz", "Saitama"},
		},
		{
			name: "equal game points broken by first places",
			stats: map[string]PlacementStats{
				"001": {GamePoints: 20, FirstPlaces: 0, SecondPlaces: 5},
				"002": {GamePoints: 20, FirstPlaces: 1},
			},
			want: []string{"Karaguro", "Saitama"},
		},
		{
			name: "equal game points broken by second places",
			stats: map[string]PlacementStats{
				"001": {GamePoints: 20, FirstPlaces: 1, SecondPlaces: 0},
				"002": {GamePoints: 20, FirstPlaces: 1, SecondPlaces: 1},
			},
			want: []string{"Karaguro", "Saitama"},
		},
		{
			name: "full tie sorted by name A to Z",
			stats: map[string]PlacementStats{
				"003": {GamePoints: 10},
				"001": {GamePoints: 10},
				"002": {GamePoints: 10},
			},
			want: []string{"Karaguro", "Saitama", "Uchiha"},
		},
		{
			name: "unknown player is kept",
			stats: map[string]PlacementStats{
				"001": {GamePoints: 5},
				"900": {GamePoints: 9},
			},
			want: []string{"Player 900", "Saitama"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Map iteration order is random, so repeat to catch unstable ordering.
			for range 50 {
				got := names(sortPlacementGps(tt.stats, players), rowName)
				if !slices.Equal(got, tt.want) {
					t.Fatalf("got %v, want %v", got, tt.want)
				}
			}
		})
	}
}
