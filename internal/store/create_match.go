package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"terramars-leaderboard/internal/leaderboard"
)

// MatchEntry is one player's row in a new match. The player is identified by
// name; CreateMatch looks the name up and fills in Result.MatchID and
// Result.PlayerID itself.
type MatchEntry struct {
	PlayerName string
	Result     leaderboard.MatchResult
}

// CreateMatch saves a match and all its results in one transaction: either
// everything is saved or nothing is. Names that don't belong to a player yet
// become new players. It returns the new match's ID.
func (s *Store) CreateMatch(ctx context.Context, datePlayed string, entries []MatchEntry) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin create match: %w", err)
	}
	defer tx.Rollback() // undoes everything unless Commit succeeded first

	res, err := tx.ExecContext(ctx, `INSERT INTO matches (date_played) VALUES (?)`, datePlayed)
	if err != nil {
		return 0, fmt.Errorf("insert match: %w", err)
	}
	matchID, err := res.LastInsertId() // the id SQLite just assigned
	if err != nil {
		return 0, fmt.Errorf("new match id: %w", err)
	}

	for _, entry := range entries {
		playerID, err := findOrCreatePlayer(ctx, tx, entry.PlayerName)
		if err != nil {
			return 0, err
		}

		r := entry.Result
		_, err = tx.ExecContext(ctx, `
			INSERT INTO match_results
				(match_id, player_id, alias, corporation, placement, victory_points, credits, game_points)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			matchID, playerID, r.Alias, r.Corporation, r.Placement, r.VictoryPoints, r.Credits, r.GamePoints)
		if err != nil {
			return 0, fmt.Errorf("insert result for %q: %w", entry.PlayerName, err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return 0, fmt.Errorf("commit match: %w", err)
	}
	return matchID, nil
}

// findOrCreatePlayer returns the ID of the player called name, ignoring
// upper/lower case, and creates the player if there is none.
func findOrCreatePlayer(ctx context.Context, tx *sql.Tx, name string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM players WHERE name = ? COLLATE NOCASE`, name).Scan(&id)
	if err == nil {
		return id, nil // found an existing player
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("find player %q: %w", name, err)
	}

	// No player with that name yet: create one.
	res, err := tx.ExecContext(ctx, `INSERT INTO players (name) VALUES (?)`, name)
	if err != nil {
		return 0, fmt.Errorf("create player %q: %w", name, err)
	}
	return res.LastInsertId()
}
