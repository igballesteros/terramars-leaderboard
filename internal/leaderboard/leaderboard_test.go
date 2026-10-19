package leaderboard

import (
	"fmt"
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

func TestLatestMatch(t *testing.T) {
	tests := []struct {
		name    string
		matches []Match
		wantID  int64
		wantOk  bool
	}{
		{"no matches", []Match{}, 0, false},
		{"mock data", matches, 4, true},
		{"unordered input", []Match{
			{ID: 10, DatePlayed: "2026-02-02"},
			{ID: 11, DatePlayed: "2026-05-05"},
			{ID: 12, DatePlayed: "2026-01-01"},
		}, 11, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := LatestMatch(tt.matches)
			if ok != tt.wantOk || got.ID != tt.wantID {
				t.Errorf("got (%d, %v), want (%d, %v)", got.ID, ok, tt.wantID, tt.wantOk)
			}
		})
	}
}

func TestResultsForMatch(t *testing.T) {
	tests := []struct {
		matchID int64
		want    int
	}{
		{1, 5},
		{4, 5},
		{999, 0},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.matchID), func(t *testing.T) {
			got := ResultsForMatch(tt.matchID, matchResults)
			if len(got) != tt.want {
				t.Fatalf("got %d results, want %d", len(got), tt.want)
			}
			for _, result := range got {
				if result.MatchID != tt.matchID {
					t.Errorf("got result for match %d", result.MatchID)
				}
			}
		})
	}
}

func TestBuildMatch(t *testing.T) {
	rowName := func(r MatchRow) string { return r.Name }

	tests := []struct {
		name    string
		results []MatchResult
		players []Player
		want    []string
	}{
		{
			name:    "mock latest match",
			results: ResultsForMatch(4, matchResults),
			players: players,
			want:    []string{"Uchiha", "Niejo", "Fsdiaz", "Saitama", "Karaguro"},
		},
		{
			name:    "equal VPs broken by credits",
			results: ResultsForMatch(2, matchResults),
			players: players,
			want:    []string{"Uchiha", "Niejo", "Karaguro", "Saitama", "Fsdiaz"},
		},
		{
			name: "equal VPs and credits broken by placement",
			results: []MatchResult{
				{MatchID: 99, PlayerID: 2, Placement: 2, VictoryPoints: 50, Credits: 10},
				{MatchID: 99, PlayerID: 1, Placement: 1, VictoryPoints: 50, Credits: 10},
			},
			players: players,
			want:    []string{"Saitama", "Karaguro"},
		},
		{
			name: "unknown player falls back to alias, then id",
			results: []MatchResult{
				{MatchID: 99, PlayerID: 900, Alias: "Guest", VictoryPoints: 60},
				{MatchID: 99, PlayerID: 901, VictoryPoints: 50},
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
			got := names(BuildMatch(tt.results, tt.players), rowName)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildMatchDoesNotMutateInput(t *testing.T) {
	results := []MatchResult{
		{MatchID: 99, PlayerID: 1, VictoryPoints: 10},
		{MatchID: 99, PlayerID: 2, VictoryPoints: 20},
	}

	BuildMatch(results, players)

	if results[0].PlayerID != 1 {
		t.Errorf("input slice was reordered")
	}
}

func TestBuildLifetimeVPs(t *testing.T) {
	type row struct {
		Name string
		VPs  int
	}
	toRows := func(rows []LifetimeVPsRow) []row {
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
				{PlayerID: 3, VictoryPoints: 50},
				{PlayerID: 1, VictoryPoints: 50},
				{PlayerID: 2, VictoryPoints: 50},
			},
			want: []row{{"Karaguro", 50}, {"Saitama", 50}, {"Uchiha", 50}},
		},
		{
			name: "unknown player is kept",
			results: []MatchResult{
				{PlayerID: 1, VictoryPoints: 40},
				{PlayerID: 900, VictoryPoints: 70},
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
			got := toRows(BuildLifetimeVPs(tt.results, players))
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildPlayersPlacementMap(t *testing.T) {
	got := buildPlayersPlacementMap(matchResults)

	want := map[int64]PlacementStats{
		1: {GamePoints: 18, FirstPlaces: 1, SecondPlaces: 0, ThirdPlaces: 0},
		2: {GamePoints: 21, FirstPlaces: 0, SecondPlaces: 1, ThirdPlaces: 2},
		3: {GamePoints: 33, FirstPlaces: 2, SecondPlaces: 0, ThirdPlaces: 1},
		4: {GamePoints: 30, FirstPlaces: 0, SecondPlaces: 3, ThirdPlaces: 0},
		5: {GamePoints: 18, FirstPlaces: 1, SecondPlaces: 0, ThirdPlaces: 1},
	}

	if len(got) != len(want) {
		t.Fatalf("got %d players, want %d", len(got), len(want))
	}
	for id, stats := range want {
		if got[id] != stats {
			t.Errorf("player %d: got %+v, want %+v", id, got[id], stats)
		}
	}
}

func TestSortPlacementGps(t *testing.T) {
	rowName := func(r PlacementRow) string { return r.Name }

	tests := []struct {
		name  string
		stats map[int64]PlacementStats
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
			stats: map[int64]PlacementStats{
				1: {GamePoints: 20, FirstPlaces: 0, SecondPlaces: 5},
				2: {GamePoints: 20, FirstPlaces: 1},
			},
			want: []string{"Karaguro", "Saitama"},
		},
		{
			name: "equal game points broken by second places",
			stats: map[int64]PlacementStats{
				1: {GamePoints: 20, FirstPlaces: 1, SecondPlaces: 0},
				2: {GamePoints: 20, FirstPlaces: 1, SecondPlaces: 1},
			},
			want: []string{"Karaguro", "Saitama"},
		},
		{
			name: "full tie sorted by name A to Z",
			stats: map[int64]PlacementStats{
				3: {GamePoints: 10},
				1: {GamePoints: 10},
				2: {GamePoints: 10},
			},
			want: []string{"Karaguro", "Saitama", "Uchiha"},
		},
		{
			name: "unknown player is kept",
			stats: map[int64]PlacementStats{
				1:   {GamePoints: 5},
				900: {GamePoints: 9},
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
