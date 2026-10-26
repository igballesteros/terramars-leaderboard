package store

import (
	"context"
	"testing"

	"terramars-leaderboard/internal/leaderboard"
)

func TestCreateMatch(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if _, err := s.SeedIfEmpty(ctx); err != nil {
		t.Fatal(err)
	}

	matchID, err := s.CreateMatch(ctx, "2026-05-05", []MatchEntry{
		{PlayerName: "saitama", Result: leaderboard.MatchResult{VictoryPoints: 80, Placement: 1, GamePoints: 12}},
		{PlayerName: "Guest Gary", Result: leaderboard.MatchResult{Alias: "GG", VictoryPoints: 60, Placement: 2, GamePoints: 0}},
	})
	if err != nil {
		t.Fatalf("CreateMatch: %v", err)
	}
	if matchID != 17 {
		t.Errorf("got match id %d, want 17 (the seed has 16 matches)", matchID)
	}

	data, err := s.LoadAll(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// "saitama" matched the existing "Saitama" (id 1); "Guest Gary" is new (id 6).
	if len(data.Players) != 6 || data.Players[5] != (leaderboard.Player{ID: 6, Name: "Guest Gary"}) {
		t.Errorf("players: got %v, want the 5 seed players plus {6 Guest Gary}", data.Players)
	}

	got := leaderboard.ResultsForMatch(matchID, data.Results)
	want := []leaderboard.MatchResult{
		{MatchID: 17, PlayerID: 1, VictoryPoints: 80, Placement: 1, GamePoints: 12},
		{MatchID: 17, PlayerID: 6, Alias: "GG", VictoryPoints: 60, Placement: 2, GamePoints: 0},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("results: got %+v, want %+v", got, want)
	}
}

func TestCreateMatchIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	// The same new player twice breaks the one-row-per-player-per-match rule on
	// the second insert, after the match and the new player were already
	// inserted. The transaction must undo all of it.
	_, err := s.CreateMatch(ctx, "2026-05-05", []MatchEntry{
		{PlayerName: "New Nora", Result: leaderboard.MatchResult{VictoryPoints: 80}},
		{PlayerName: "New Nora", Result: leaderboard.MatchResult{VictoryPoints: 60}},
	})
	if err == nil {
		t.Fatal("CreateMatch succeeded, want an error for the duplicate player")
	}

	data, err := s.LoadAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Players) != 0 || len(data.Matches) != 0 || len(data.Results) != 0 {
		t.Errorf("failed CreateMatch left data behind: %+v", data)
	}
}
