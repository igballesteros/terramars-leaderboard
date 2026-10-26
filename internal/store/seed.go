package store

import (
	"context"
	"fmt"

	"terramars-leaderboard/internal/leaderboard"
)

// SeedIfEmpty fills an empty database with the mock data below. It does
// nothing if there is already at least one player. It reports whether it seeded.
func (s *Store) SeedIfEmpty(ctx context.Context) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM players`).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("count players: %w", err)
	}
	if count > 0 {
		return false, nil
	}

	err = s.Seed(ctx, seedPlayers, seedMatches, seedResults)
	if err != nil {
		return false, err
	}
	return true, nil
}

// Seed inserts the given players, matches and results with the IDs they
// already have. SeedIfEmpty uses it for the mock data; tests use it to load
// their own fixtures.
func (s *Store) Seed(ctx context.Context, players []leaderboard.Player, matches []leaderboard.Match, results []leaderboard.MatchResult) error {
	// A transaction: either every insert below is saved, or none of them are.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed: %w", err)
	}
	defer tx.Rollback() // undoes everything unless Commit succeeded first

	for _, p := range players {
		_, err := tx.ExecContext(ctx, `INSERT INTO players (id, name) VALUES (?, ?)`, p.ID, p.Name)
		if err != nil {
			return fmt.Errorf("seed player %d: %w", p.ID, err)
		}
	}

	for _, m := range matches {
		_, err := tx.ExecContext(ctx, `INSERT INTO matches (id, date_played) VALUES (?, ?)`, m.ID, m.DatePlayed)
		if err != nil {
			return fmt.Errorf("seed match %d: %w", m.ID, err)
		}
	}

	for _, r := range results {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO match_results
				(match_id, player_id, alias, corporation, placement, victory_points, credits, game_points)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			r.MatchID, r.PlayerID, r.Alias, r.Corporation, r.Placement, r.VictoryPoints, r.Credits, r.GamePoints)
		if err != nil {
			return fmt.Errorf("seed result (match %d, player %d): %w", r.MatchID, r.PlayerID, err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}
	return nil
}

// Mock data used by SeedIfEmpty (run the server with -seed): 16 matches from
// January 2025 to April 2026, 3 to 5 players each, with each player's usual
// aliases. Placements and game points follow leaderboard.ScoreMatch (the
// tests check this). Match 7 has an exact tie for 2nd place.

var seedPlayers = []leaderboard.Player{
	{ID: 1, Name: "Saitama"},
	{ID: 2, Name: "Karaguro"},
	{ID: 3, Name: "Uchiha"},
	{ID: 4, Name: "Niejo"},
	{ID: 5, Name: "Fsdiaz"},
}

var seedMatches = []leaderboard.Match{
	{ID: 1, DatePlayed: "2025-01-18"},
	{ID: 2, DatePlayed: "2025-02-15"},
	{ID: 3, DatePlayed: "2025-03-22"},
	{ID: 4, DatePlayed: "2025-04-12"},
	{ID: 5, DatePlayed: "2025-05-17"},
	{ID: 6, DatePlayed: "2025-06-21"},
	{ID: 7, DatePlayed: "2025-07-19"},
	{ID: 8, DatePlayed: "2025-08-16"},
	{ID: 9, DatePlayed: "2025-09-13"},
	{ID: 10, DatePlayed: "2025-10-18"},
	{ID: 11, DatePlayed: "2025-11-15"},
	{ID: 12, DatePlayed: "2025-12-20"},
	{ID: 13, DatePlayed: "2026-01-01"},
	{ID: 14, DatePlayed: "2026-02-02"},
	{ID: 15, DatePlayed: "2026-03-03"},
	{ID: 16, DatePlayed: "2026-04-04"},
}

var seedResults = []leaderboard.MatchResult{
	// match 1: 2025-01-18, 5 players
	{MatchID: 1, PlayerID: 1, Alias: "igb", Corporation: "Viron", Placement: 1, VictoryPoints: 99, Credits: 12, GamePoints: 12},
	{MatchID: 1, PlayerID: 2, Alias: "Guro", Corporation: "Credicor", Placement: 3, VictoryPoints: 96, Credits: 12, GamePoints: 6},
	{MatchID: 1, PlayerID: 3, Alias: "milow", Corporation: "United Nations Mars Initiative", Placement: 5, VictoryPoints: 51, Credits: 70, GamePoints: 0},
	{MatchID: 1, PlayerID: 4, Alias: "Wilson", Corporation: "Aphrodite", Placement: 4, VictoryPoints: 72, Credits: 3, GamePoints: 3},
	{MatchID: 1, PlayerID: 5, Alias: "", Corporation: "Point Luna", Placement: 2, VictoryPoints: 98, Credits: 117, GamePoints: 9},
	// match 2: 2025-02-15, 4 players
	{MatchID: 2, PlayerID: 1, Alias: "Tama", Corporation: "Robinson Industries", Placement: 4, VictoryPoints: 52, Credits: 14, GamePoints: 0},
	{MatchID: 2, PlayerID: 3, Alias: "", Corporation: "Interplanetary Cinematics", Placement: 2, VictoryPoints: 95, Credits: 11, GamePoints: 8},
	{MatchID: 2, PlayerID: 4, Alias: "", Corporation: "Cheung Shing Mars", Placement: 1, VictoryPoints: 106, Credits: 97, GamePoints: 12},
	{MatchID: 2, PlayerID: 5, Alias: "dlu", Corporation: "Phobolog", Placement: 3, VictoryPoints: 89, Credits: 67, GamePoints: 4},
	// match 3: 2025-03-22, 5 players
	{MatchID: 3, PlayerID: 1, Alias: "", Corporation: "Valley Trust", Placement: 4, VictoryPoints: 79, Credits: 44, GamePoints: 3},
	{MatchID: 3, PlayerID: 2, Alias: "Karagro", Corporation: "Point Luna", Placement: 2, VictoryPoints: 87, Credits: 20, GamePoints: 9},
	{MatchID: 3, PlayerID: 3, Alias: "", Corporation: "Credicor", Placement: 1, VictoryPoints: 90, Credits: 37, GamePoints: 12},
	{MatchID: 3, PlayerID: 4, Alias: "Cornejo", Corporation: "Poseidon", Placement: 5, VictoryPoints: 66, Credits: 85, GamePoints: 0},
	{MatchID: 3, PlayerID: 5, Alias: "", Corporation: "Thorgate", Placement: 3, VictoryPoints: 83, Credits: 72, GamePoints: 6},
	// match 4: 2025-04-12, 3 players
	{MatchID: 4, PlayerID: 1, Alias: "", Corporation: "Arklight", Placement: 3, VictoryPoints: 67, Credits: 64, GamePoints: 0},
	{MatchID: 4, PlayerID: 2, Alias: "", Corporation: "Robinson Industries", Placement: 2, VictoryPoints: 91, Credits: 65, GamePoints: 6},
	{MatchID: 4, PlayerID: 5, Alias: "dlu", Corporation: "Cheung Shing Mars", Placement: 1, VictoryPoints: 112, Credits: 114, GamePoints: 12},
	// match 5: 2025-05-17, 5 players
	{MatchID: 5, PlayerID: 1, Alias: "", Corporation: "Phobolog", Placement: 4, VictoryPoints: 67, Credits: 33, GamePoints: 3},
	{MatchID: 5, PlayerID: 2, Alias: "Guro", Corporation: "Inventrix", Placement: 1, VictoryPoints: 103, Credits: 25, GamePoints: 12},
	{MatchID: 5, PlayerID: 3, Alias: "", Corporation: "Valley Trust", Placement: 3, VictoryPoints: 70, Credits: 109, GamePoints: 6},
	{MatchID: 5, PlayerID: 4, Alias: "", Corporation: "Manutech", Placement: 2, VictoryPoints: 88, Credits: 33, GamePoints: 9},
	{MatchID: 5, PlayerID: 5, Alias: "", Corporation: "Point Luna", Placement: 5, VictoryPoints: 65, Credits: 93, GamePoints: 0},
	// match 6: 2025-06-21, 4 players
	{MatchID: 6, PlayerID: 1, Alias: "", Corporation: "Saturn Systems", Placement: 4, VictoryPoints: 57, Credits: 119, GamePoints: 0},
	{MatchID: 6, PlayerID: 2, Alias: "Guro", Corporation: "Robinson Industries", Placement: 1, VictoryPoints: 101, Credits: 40, GamePoints: 12},
	{MatchID: 6, PlayerID: 3, Alias: "", Corporation: "Poseidon", Placement: 3, VictoryPoints: 77, Credits: 1, GamePoints: 4},
	{MatchID: 6, PlayerID: 5, Alias: "", Corporation: "Manutech", Placement: 2, VictoryPoints: 93, Credits: 92, GamePoints: 8},
	// match 7: 2025-07-19, 5 players
	{MatchID: 7, PlayerID: 1, Alias: "igna19bg", Corporation: "Teractor", Placement: 1, VictoryPoints: 102, Credits: 79, GamePoints: 12},
	{MatchID: 7, PlayerID: 2, Alias: "", Corporation: "Helion", Placement: 2, VictoryPoints: 90, Credits: 42, GamePoints: 9},
	{MatchID: 7, PlayerID: 3, Alias: "milow", Corporation: "Inventrix", Placement: 4, VictoryPoints: 79, Credits: 110, GamePoints: 3},
	{MatchID: 7, PlayerID: 4, Alias: "", Corporation: "Tharsis Republic", Placement: 5, VictoryPoints: 67, Credits: 32, GamePoints: 0},
	{MatchID: 7, PlayerID: 5, Alias: "", Corporation: "Arklight", Placement: 2, VictoryPoints: 90, Credits: 42, GamePoints: 9},
	// match 8: 2025-08-16, 5 players
	{MatchID: 8, PlayerID: 1, Alias: "", Corporation: "Interplanetary Cinematics", Placement: 5, VictoryPoints: 48, Credits: 118, GamePoints: 0},
	{MatchID: 8, PlayerID: 2, Alias: "Karagro", Corporation: "Mining Guild", Placement: 1, VictoryPoints: 91, Credits: 96, GamePoints: 12},
	{MatchID: 8, PlayerID: 3, Alias: "milow", Corporation: "Teractor", Placement: 3, VictoryPoints: 81, Credits: 77, GamePoints: 6},
	{MatchID: 8, PlayerID: 4, Alias: "Cornejo", Corporation: "United Nations Mars Initiative", Placement: 4, VictoryPoints: 54, Credits: 83, GamePoints: 3},
	{MatchID: 8, PlayerID: 5, Alias: "dlu", Corporation: "Stormcraft Incorporated", Placement: 2, VictoryPoints: 84, Credits: 71, GamePoints: 9},
	// match 9: 2025-09-13, 4 players
	{MatchID: 9, PlayerID: 1, Alias: "igna19bg", Corporation: "Manutech", Placement: 1, VictoryPoints: 107, Credits: 70, GamePoints: 12},
	{MatchID: 9, PlayerID: 2, Alias: "Karagro", Corporation: "Valley Trust", Placement: 4, VictoryPoints: 60, Credits: 106, GamePoints: 0},
	{MatchID: 9, PlayerID: 3, Alias: "", Corporation: "Vitor", Placement: 3, VictoryPoints: 98, Credits: 51, GamePoints: 4},
	{MatchID: 9, PlayerID: 5, Alias: "", Corporation: "Ecoline", Placement: 2, VictoryPoints: 101, Credits: 6, GamePoints: 8},
	// match 10: 2025-10-18, 3 players
	{MatchID: 10, PlayerID: 1, Alias: "igna19bg", Corporation: "Stormcraft Incorporated", Placement: 1, VictoryPoints: 95, Credits: 114, GamePoints: 12},
	{MatchID: 10, PlayerID: 3, Alias: "Camilo", Corporation: "Interplanetary Cinematics", Placement: 2, VictoryPoints: 91, Credits: 91, GamePoints: 6},
	{MatchID: 10, PlayerID: 5, Alias: "dlu", Corporation: "Viron", Placement: 3, VictoryPoints: 64, Credits: 69, GamePoints: 0},
	// match 11: 2025-11-15, 5 players
	{MatchID: 11, PlayerID: 1, Alias: "", Corporation: "Teractor", Placement: 2, VictoryPoints: 88, Credits: 38, GamePoints: 9},
	{MatchID: 11, PlayerID: 2, Alias: "", Corporation: "Interplanetary Cinematics", Placement: 4, VictoryPoints: 53, Credits: 1, GamePoints: 3},
	{MatchID: 11, PlayerID: 3, Alias: "", Corporation: "Vitor", Placement: 3, VictoryPoints: 86, Credits: 38, GamePoints: 6},
	{MatchID: 11, PlayerID: 4, Alias: "", Corporation: "Morning Star Inc.", Placement: 5, VictoryPoints: 52, Credits: 21, GamePoints: 0},
	{MatchID: 11, PlayerID: 5, Alias: "", Corporation: "Credicor", Placement: 1, VictoryPoints: 95, Credits: 114, GamePoints: 12},
	// match 12: 2025-12-20, 4 players
	{MatchID: 12, PlayerID: 2, Alias: "Karagro", Corporation: "Valley Trust", Placement: 1, VictoryPoints: 111, Credits: 113, GamePoints: 12},
	{MatchID: 12, PlayerID: 3, Alias: "Camilo", Corporation: "Inventrix", Placement: 3, VictoryPoints: 73, Credits: 30, GamePoints: 4},
	{MatchID: 12, PlayerID: 4, Alias: "", Corporation: "Robinson Industries", Placement: 4, VictoryPoints: 61, Credits: 53, GamePoints: 0},
	{MatchID: 12, PlayerID: 5, Alias: "", Corporation: "Saturn Systems", Placement: 2, VictoryPoints: 83, Credits: 18, GamePoints: 8},
	// match 13: 2026-01-01, 5 players
	{MatchID: 13, PlayerID: 1, Alias: "", Corporation: "Credicor", Placement: 1, VictoryPoints: 90, Credits: 100, GamePoints: 12},
	{MatchID: 13, PlayerID: 2, Alias: "", Corporation: "Ecoline", Placement: 2, VictoryPoints: 80, Credits: 90, GamePoints: 9},
	{MatchID: 13, PlayerID: 3, Alias: "", Corporation: "Helion", Placement: 3, VictoryPoints: 75, Credits: 80, GamePoints: 6},
	{MatchID: 13, PlayerID: 4, Alias: "", Corporation: "Mining Guild", Placement: 4, VictoryPoints: 70, Credits: 70, GamePoints: 3},
	{MatchID: 13, PlayerID: 5, Alias: "", Corporation: "Interplanetary Cinematics", Placement: 5, VictoryPoints: 65, Credits: 60, GamePoints: 0},
	// match 14: 2026-02-02, 5 players
	{MatchID: 14, PlayerID: 1, Alias: "Tama", Corporation: "Inventrix", Placement: 4, VictoryPoints: 55, Credits: 80, GamePoints: 3},
	{MatchID: 14, PlayerID: 2, Alias: "Guro", Corporation: "Phobolog", Placement: 3, VictoryPoints: 65, Credits: 100, GamePoints: 6},
	{MatchID: 14, PlayerID: 3, Alias: "milow", Corporation: "Tharsis Republic", Placement: 1, VictoryPoints: 100, Credits: 54, GamePoints: 12},
	{MatchID: 14, PlayerID: 4, Alias: "Cornejo", Corporation: "Thorgate", Placement: 2, VictoryPoints: 100, Credits: 32, GamePoints: 9},
	{MatchID: 14, PlayerID: 5, Alias: "dlu", Corporation: "United Nations Mars Initiative", Placement: 5, VictoryPoints: 50, Credits: 200, GamePoints: 0},
	// match 15: 2026-03-03, 5 players
	{MatchID: 15, PlayerID: 1, Alias: "", Corporation: "Teractor", Placement: 5, VictoryPoints: 48, Credits: 40, GamePoints: 0},
	{MatchID: 15, PlayerID: 2, Alias: "", Corporation: "Saturn Systems", Placement: 3, VictoryPoints: 78, Credits: 15, GamePoints: 6},
	{MatchID: 15, PlayerID: 3, Alias: "Camilo", Corporation: "Credicor", Placement: 4, VictoryPoints: 55, Credits: 110, GamePoints: 3},
	{MatchID: 15, PlayerID: 4, Alias: "Wilsin", Corporation: "Ecoline", Placement: 2, VictoryPoints: 85, Credits: 48, GamePoints: 9},
	{MatchID: 15, PlayerID: 5, Alias: "", Corporation: "Point Luna", Placement: 1, VictoryPoints: 88, Credits: 87, GamePoints: 12},
	// match 16: 2026-04-04, 5 players
	{MatchID: 16, PlayerID: 1, Alias: "", Corporation: "Valley Trust", Placement: 4, VictoryPoints: 70, Credits: 16, GamePoints: 3},
	{MatchID: 16, PlayerID: 2, Alias: "", Corporation: "Vitor", Placement: 5, VictoryPoints: 65, Credits: 66, GamePoints: 0},
	{MatchID: 16, PlayerID: 3, Alias: "", Corporation: "Phobolog", Placement: 1, VictoryPoints: 93, Credits: 70, GamePoints: 12},
	{MatchID: 16, PlayerID: 4, Alias: "", Corporation: "Thorgate", Placement: 2, VictoryPoints: 90, Credits: 94, GamePoints: 9},
	{MatchID: 16, PlayerID: 5, Alias: "", Corporation: "Ecoline", Placement: 3, VictoryPoints: 86, Credits: 10, GamePoints: 6},
}
