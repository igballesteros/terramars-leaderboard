package store

import (
	"context"
	"errors"
	"testing"

	"terramars-leaderboard/internal/leaderboard"
)

func TestUpdateMatch(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if _, err := s.SeedIfEmpty(ctx); err != nil {
		t.Fatal(err)
	}

	// Match 16 had 5 players; it becomes a 2-player match on a new date, with
	// one existing player (any case) and one new one.
	err := s.UpdateMatch(ctx, 16, "2026-04-05", []MatchEntry{
		{PlayerName: "uchiha", Result: leaderboard.MatchResult{Corporation: "Phobolog", VictoryPoints: 93, Credits: 70, Placement: 1, GamePoints: 12}},
		{PlayerName: "Guest Gary", Result: leaderboard.MatchResult{VictoryPoints: 50, Placement: 2, GamePoints: 0}},
	})
	if err != nil {
		t.Fatalf("UpdateMatch: %v", err)
	}

	data, err := s.LoadAll(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(data.Matches) != len(seedMatches) {
		t.Errorf("got %d matches, want %d (updating doesn't add or remove matches)", len(data.Matches), len(seedMatches))
	}
	for _, m := range data.Matches {
		if m.ID == 16 && m.DatePlayed != "2026-04-05" {
			t.Errorf("match 16 date = %q, want 2026-04-05", m.DatePlayed)
		}
	}

	got := leaderboard.ResultsForMatch(16, data.Results)
	want := []leaderboard.MatchResult{
		{MatchID: 16, PlayerID: 3, Corporation: "Phobolog", VictoryPoints: 93, Credits: 70, Placement: 1, GamePoints: 12},
		{MatchID: 16, PlayerID: 6, VictoryPoints: 50, Placement: 2, GamePoints: 0},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("results: got %+v, want %+v", got, want)
	}

	// Other matches are untouched.
	if n := len(leaderboard.ResultsForMatch(15, data.Results)); n != 5 {
		t.Errorf("match 15 has %d results, want 5", n)
	}
}

func TestUpdateMatchIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if _, err := s.SeedIfEmpty(ctx); err != nil {
		t.Fatal(err)
	}

	// The same player twice fails on the second insert, after the date was
	// changed and the old results deleted. All of it must be undone.
	err := s.UpdateMatch(ctx, 16, "1999-01-01", []MatchEntry{
		{PlayerName: "Saitama", Result: leaderboard.MatchResult{VictoryPoints: 80}},
		{PlayerName: "Saitama", Result: leaderboard.MatchResult{VictoryPoints: 60}},
	})
	if err == nil {
		t.Fatal("UpdateMatch succeeded, want an error for the duplicate player")
	}

	data, err := s.LoadAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := leaderboard.ResultsForMatch(16, data.Results); len(got) != 5 {
		t.Errorf("match 16 has %d results after a failed update, want the original 5", len(got))
	}
	for _, m := range data.Matches {
		if m.ID == 16 && m.DatePlayed != "2026-04-04" {
			t.Errorf("match 16 date = %q after a failed update, want 2026-04-04", m.DatePlayed)
		}
	}
}

func TestUpdateMatchNotFound(t *testing.T) {
	s := openTestStore(t)

	err := s.UpdateMatch(context.Background(), 999, "2026-01-01", nil)
	if !errors.Is(err, ErrMatchNotFound) {
		t.Errorf("got %v, want ErrMatchNotFound", err)
	}
}

func TestDeleteMatch(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if _, err := s.SeedIfEmpty(ctx); err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteMatch(ctx, 16); err != nil {
		t.Fatalf("DeleteMatch: %v", err)
	}

	data, err := s.LoadAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Matches) != len(seedMatches)-1 {
		t.Errorf("got %d matches, want %d", len(data.Matches), len(seedMatches)-1)
	}
	if got := leaderboard.ResultsForMatch(16, data.Results); len(got) != 0 {
		t.Errorf("match 16 still has %d results", len(got))
	}
	if len(data.Players) != len(seedPlayers) {
		t.Errorf("got %d players, want %d (deleting a match keeps its players)", len(data.Players), len(seedPlayers))
	}

	// Deleting it again: not found.
	if err := s.DeleteMatch(ctx, 16); !errors.Is(err, ErrMatchNotFound) {
		t.Errorf("second DeleteMatch: got %v, want ErrMatchNotFound", err)
	}
}
