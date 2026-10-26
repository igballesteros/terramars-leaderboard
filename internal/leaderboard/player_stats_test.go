package leaderboard

import (
	"slices"
	"testing"
)

func TestBuildPlayerList(t *testing.T) {
	// A registered player with no matches is listed too, with zeros.
	withNewcomer := append(slices.Clone(players), Player{ID: 6, Name: "Aaron"})

	got := BuildPlayerList(matchResults, withNewcomer)

	want := []PlayerListRow{
		{PlayerID: 6, Name: "Aaron"},
		{PlayerID: 5, Name: "Fsdiaz", MatchesPlayed: 4, VictoryPoints: 289, GamePoints: 18, Aliases: "dlu"},
		{PlayerID: 2, Name: "Karaguro", MatchesPlayed: 4, VictoryPoints: 288, GamePoints: 21, Aliases: "Koniburo"},
		{PlayerID: 4, Name: "Niejo", MatchesPlayed: 4, VictoryPoints: 345, GamePoints: 30, Aliases: "Wilsin, bbyryu"},
		{PlayerID: 1, Name: "Saitama", MatchesPlayed: 4, VictoryPoints: 263, GamePoints: 18, Aliases: "Saritama"},
		{PlayerID: 3, Name: "Uchiha", MatchesPlayed: 4, VictoryPoints: 323, GamePoints: 33, Aliases: "Milo, Miloca"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestPlayerHistory(t *testing.T) {
	got := PlayerHistory(3, matches, matchResults) // Uchiha

	want := []PlayerMatchRow{
		{MatchID: 4, DatePlayed: "2026-04-04", Players: 5, Corporation: "Phobolog", Placement: 1, VictoryPoints: 93, Credits: 70, GamePoints: 12},
		{MatchID: 3, DatePlayed: "2026-03-03", Players: 5, Alias: "Miloca", Corporation: "Credicor", Placement: 4, VictoryPoints: 55, Credits: 110, GamePoints: 3},
		{MatchID: 2, DatePlayed: "2026-02-02", Players: 5, Alias: "Milo", Corporation: "Tharsis Republic", Placement: 1, VictoryPoints: 100, Credits: 54, GamePoints: 12},
		{MatchID: 1, DatePlayed: "2026-01-01", Players: 5, Corporation: "Helion", Placement: 3, VictoryPoints: 75, Credits: 80, GamePoints: 6},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestPlayerHistoryNewestFirst(t *testing.T) {
	// Two matches on the same day: the later one (higher id) comes first.
	sameDay := []Match{{ID: 7, DatePlayed: "2026-06-01"}, {ID: 8, DatePlayed: "2026-06-01"}, {ID: 9, DatePlayed: "2026-05-01"}}
	results := []MatchResult{
		{MatchID: 9, PlayerID: 1}, {MatchID: 7, PlayerID: 1}, {MatchID: 8, PlayerID: 1},
		{MatchID: 8, PlayerID: 2},
	}

	got := []int64{}
	for _, row := range PlayerHistory(1, sameDay, results) {
		got = append(got, row.MatchID)
	}
	if want := []int64{8, 7, 9}; !slices.Equal(got, want) {
		t.Errorf("got match order %v, want %v", got, want)
	}
}

func TestPlayerHistoryNoMatches(t *testing.T) {
	if got := PlayerHistory(99, matches, matchResults); len(got) != 0 {
		t.Errorf("got %d rows for a player with no matches, want 0", len(got))
	}
}

func TestBuildPlayerSummary(t *testing.T) {
	tests := []struct {
		name     string
		playerID int64
		want     PlayerSummary
	}{
		{
			name:     "Uchiha: 2nd in VPs, 1st in placements",
			playerID: 3,
			want: PlayerSummary{
				MatchesPlayed: 4, VictoryPoints: 323, VPsRank: 2,
				PlacementStats: PlacementStats{GamePoints: 33, FirstPlaces: 2, SecondPlaces: 0, ThirdPlaces: 1},
				PlacementsRank: 1,
			},
		},
		{
			name:     "Niejo: 1st in VPs, 2nd in placements",
			playerID: 4,
			want: PlayerSummary{
				MatchesPlayed: 4, VictoryPoints: 345, VPsRank: 1,
				PlacementStats: PlacementStats{GamePoints: 30, FirstPlaces: 0, SecondPlaces: 3, ThirdPlaces: 0},
				PlacementsRank: 2,
			},
		},
		{
			name:     "no matches: all zeros",
			playerID: 99,
			want:     PlayerSummary{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildPlayerSummary(tt.playerID, matchResults, players)
			if got != tt.want {
				t.Errorf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestPlayerAliases(t *testing.T) {
	results := []MatchResult{
		{PlayerID: 1, Alias: "Tama"},
		{PlayerID: 1, Alias: "igb"},
		{PlayerID: 1, Alias: "igb"},
		{PlayerID: 1, Alias: ""},     // no alias: skipped
		{PlayerID: 1, Alias: "Bmax"}, // used once, like Tama: A to Z
		{PlayerID: 2, Alias: "Guro"}, // someone else's
	}

	got := PlayerAliases(1, results)
	if want := []string{"igb", "Bmax", "Tama"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	if got := PlayerAliases(99, results); len(got) != 0 {
		t.Errorf("player with no results: got %v, want none", got)
	}
}
