package store

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
)

// openTestStore creates a fresh database in a temporary folder that Go
// deletes when the test ends.
func openTestStore(t *testing.T) *Store {
	t.Helper()

	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestOpenTwice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")

	// CREATE TABLE IF NOT EXISTS makes reopening an existing database safe.
	for range 2 {
		s, err := Open(path)
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		s.Close()
	}
}

func TestEmptyDatabase(t *testing.T) {
	data, err := openTestStore(t).LoadAll(context.Background())
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}

	if len(data.Players) != 0 || len(data.Matches) != 0 || len(data.Results) != 0 {
		t.Errorf("new database should be empty, got %+v", data)
	}
}

func TestSeedIfEmpty(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	seeded, err := s.SeedIfEmpty(ctx)
	if err != nil || !seeded {
		t.Fatalf("first SeedIfEmpty: seeded=%v err=%v, want true, nil", seeded, err)
	}

	seeded, err = s.SeedIfEmpty(ctx)
	if err != nil || seeded {
		t.Fatalf("second SeedIfEmpty: seeded=%v err=%v, want false, nil", seeded, err)
	}

	// What comes back out must match exactly what went in.
	data, err := s.LoadAll(ctx)
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	if !slices.Equal(data.Players, seedPlayers) {
		t.Errorf("players: got %v, want %v", data.Players, seedPlayers)
	}
	if !slices.Equal(data.Matches, seedMatches) {
		t.Errorf("matches: got %v, want %v", data.Matches, seedMatches)
	}
	if !slices.Equal(data.Results, seedResults) {
		t.Errorf("results: got %v, want %v", data.Results, seedResults)
	}
}

func TestForeignKeysEnforced(t *testing.T) {
	s := openTestStore(t)

	// Match 999 and player 999 don't exist, so the database must refuse this row.
	_, err := s.db.Exec(`INSERT INTO match_results
		(match_id, player_id, placement, victory_points, credits, game_points)
		VALUES (999, 999, 1, 50, 10, 12)`)
	if err == nil {
		t.Fatal("insert with unknown match and player succeeded, want foreign key error")
	}
}

func TestDeleteMatchDeletesResults(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if _, err := s.SeedIfEmpty(ctx); err != nil {
		t.Fatal(err)
	}

	// ON DELETE CASCADE: removing a match removes its results too.
	if _, err := s.db.Exec(`DELETE FROM matches WHERE id = 1`); err != nil {
		t.Fatal(err)
	}

	results, err := s.Results(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 15 {
		t.Errorf("got %d results, want 15 (20 minus the 5 from match 1)", len(results))
	}
}
