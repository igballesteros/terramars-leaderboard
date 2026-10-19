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

	// A transaction: either every insert below is saved, or none of them are.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin seed: %w", err)
	}
	defer tx.Rollback() // undoes everything unless Commit succeeded first

	for _, p := range seedPlayers {
		_, err := tx.ExecContext(ctx, `INSERT INTO players (id, name) VALUES (?, ?)`, p.ID, p.Name)
		if err != nil {
			return false, fmt.Errorf("seed player %d: %w", p.ID, err)
		}
	}

	for _, m := range seedMatches {
		_, err := tx.ExecContext(ctx, `INSERT INTO matches (id, date_played) VALUES (?, ?)`, m.ID, m.DatePlayed)
		if err != nil {
			return false, fmt.Errorf("seed match %d: %w", m.ID, err)
		}
	}

	for _, r := range seedResults {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO match_results
				(match_id, player_id, alias, corporation, placement, victory_points, credits, game_points)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			r.MatchID, r.PlayerID, r.Alias, r.Corporation, r.Placement, r.VictoryPoints, r.Credits, r.GamePoints)
		if err != nil {
			return false, fmt.Errorf("seed result (match %d, player %d): %w", r.MatchID, r.PlayerID, err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return false, fmt.Errorf("commit seed: %w", err)
	}
	return true, nil
}

// Mock data used by SeedIfEmpty (run the server with -seed).

var seedPlayers = []leaderboard.Player{
	{ID: 1, Name: "Saitama"},
	{ID: 2, Name: "Karaguro"},
	{ID: 3, Name: "Uchiha"},
	{ID: 4, Name: "Niejo"},
	{ID: 5, Name: "Fsdiaz"},
}

var seedMatches = []leaderboard.Match{
	{ID: 1, DatePlayed: "2026-01-01"},
	{ID: 2, DatePlayed: "2026-02-02"},
	{ID: 3, DatePlayed: "2026-03-03"},
	{ID: 4, DatePlayed: "2026-04-04"},
}

var seedResults = []leaderboard.MatchResult{
	// game 1
	{MatchID: 1, PlayerID: 1, Alias: "", Corporation: "Credicor", Placement: 1, VictoryPoints: 90, Credits: 100, GamePoints: 12},
	{MatchID: 1, PlayerID: 2, Alias: "", Corporation: "Ecoline", Placement: 2, VictoryPoints: 80, Credits: 90, GamePoints: 9},
	{MatchID: 1, PlayerID: 3, Alias: "", Corporation: "Helion", Placement: 3, VictoryPoints: 75, Credits: 80, GamePoints: 6},
	{MatchID: 1, PlayerID: 4, Alias: "", Corporation: "Mining Guild", Placement: 4, VictoryPoints: 70, Credits: 70, GamePoints: 3},
	{MatchID: 1, PlayerID: 5, Alias: "", Corporation: "Interplanetary Cinematics", Placement: 5, VictoryPoints: 65, Credits: 60, GamePoints: 0},
	// game 2
	{MatchID: 2, PlayerID: 1, Alias: "Saritama", Corporation: "Inventrix", Placement: 4, VictoryPoints: 55, Credits: 80, GamePoints: 3},
	{MatchID: 2, PlayerID: 2, Alias: "Koniburo", Corporation: "Phobolog", Placement: 3, VictoryPoints: 65, Credits: 100, GamePoints: 6},
	{MatchID: 2, PlayerID: 3, Alias: "Milo", Corporation: "Tharsis Republic", Placement: 1, VictoryPoints: 100, Credits: 54, GamePoints: 12},
	{MatchID: 2, PlayerID: 4, Alias: "bbyryu", Corporation: "Thorgate", Placement: 2, VictoryPoints: 100, Credits: 32, GamePoints: 9},
	{MatchID: 2, PlayerID: 5, Alias: "dlu", Corporation: "United Nations Mars Initiative", Placement: 5, VictoryPoints: 50, Credits: 200, GamePoints: 0},
	// game 3
	{MatchID: 3, PlayerID: 1, Alias: "", Corporation: "Teractor", Placement: 5, VictoryPoints: 48, Credits: 40, GamePoints: 0},
	{MatchID: 3, PlayerID: 2, Alias: "", Corporation: "Saturn Systems", Placement: 3, VictoryPoints: 78, Credits: 15, GamePoints: 6},
	{MatchID: 3, PlayerID: 3, Alias: "Miloca", Corporation: "Credicor", Placement: 4, VictoryPoints: 55, Credits: 110, GamePoints: 3},
	{MatchID: 3, PlayerID: 4, Alias: "Wilsin", Corporation: "Ecoline", Placement: 2, VictoryPoints: 85, Credits: 48, GamePoints: 9},
	{MatchID: 3, PlayerID: 5, Alias: "", Corporation: "Point Luna", Placement: 1, VictoryPoints: 88, Credits: 87, GamePoints: 12},
	// game 4
	{MatchID: 4, PlayerID: 1, Alias: "", Corporation: "Valley Trust", Placement: 4, VictoryPoints: 70, Credits: 16, GamePoints: 3},
	{MatchID: 4, PlayerID: 2, Alias: "", Corporation: "Vitor", Placement: 5, VictoryPoints: 65, Credits: 66, GamePoints: 0},
	{MatchID: 4, PlayerID: 3, Alias: "", Corporation: "Phobolog", Placement: 1, VictoryPoints: 93, Credits: 70, GamePoints: 12},
	{MatchID: 4, PlayerID: 4, Alias: "", Corporation: "Thorgate", Placement: 2, VictoryPoints: 90, Credits: 94, GamePoints: 9},
	{MatchID: 4, PlayerID: 5, Alias: "", Corporation: "Ecoline", Placement: 3, VictoryPoints: 86, Credits: 10, GamePoints: 6},
}
