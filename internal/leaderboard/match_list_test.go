package leaderboard

import (
	"slices"
	"testing"
)

func TestBuildMatchList(t *testing.T) {
	got := BuildMatchList(matches, matchResults, players)

	want := []MatchListRow{
		{MatchID: 4, DatePlayed: "2026-04-04", Players: 5, Winners: "Uchiha"},
		{MatchID: 3, DatePlayed: "2026-03-03", Players: 5, Winners: "Fsdiaz"},
		{MatchID: 2, DatePlayed: "2026-02-02", Players: 5, Winners: "Uchiha"},
		{MatchID: 1, DatePlayed: "2026-01-01", Players: 5, Winners: "Saitama"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestBuildMatchListTiedWinners(t *testing.T) {
	results := []MatchResult{
		{MatchID: 1, PlayerID: 1, Placement: 1, VictoryPoints: 80, Credits: 10},
		{MatchID: 1, PlayerID: 3, Placement: 1, VictoryPoints: 80, Credits: 10},
		{MatchID: 1, PlayerID: 2, Placement: 3, VictoryPoints: 60},
	}

	got := BuildMatchList([]Match{{ID: 1, DatePlayed: "2026-01-01"}}, results, players)

	if len(got) != 1 || got[0].Winners != "Saitama, Uchiha" || got[0].Players != 3 {
		t.Errorf("got %+v, want 3 players and winners \"Saitama, Uchiha\"", got)
	}
}

func TestBuildMatchListEmpty(t *testing.T) {
	if got := BuildMatchList(nil, nil, players); len(got) != 0 {
		t.Errorf("got %d rows, want 0", len(got))
	}
}
