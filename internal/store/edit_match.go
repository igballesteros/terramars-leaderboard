package store

import (
	"context"
	"errors"
	"fmt"
)

// ErrMatchNotFound is returned when a match ID doesn't exist (e.g. it was
// deleted in another tab).
var ErrMatchNotFound = errors.New("match not found")

// UpdateMatch replaces a match's date and all its results in one transaction.
// The old results are deleted and the entries saved in their place, the same
// way CreateMatch saves them. Players who no longer appear in any match are
// kept (they may play again).
func (s *Store) UpdateMatch(ctx context.Context, matchID int64, datePlayed string, entries []MatchEntry) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update match: %w", err)
	}
	defer tx.Rollback() // undoes everything unless Commit succeeded first

	res, err := tx.ExecContext(ctx, `UPDATE matches SET date_played = ? WHERE id = ?`, datePlayed, matchID)
	if err != nil {
		return fmt.Errorf("update match %d: %w", matchID, err)
	}
	updated, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update match %d: %w", matchID, err)
	}
	if updated == 0 {
		return ErrMatchNotFound
	}

	_, err = tx.ExecContext(ctx, `DELETE FROM match_results WHERE match_id = ?`, matchID)
	if err != nil {
		return fmt.Errorf("delete old results of match %d: %w", matchID, err)
	}

	err = insertResults(ctx, tx, matchID, entries)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit match %d: %w", matchID, err)
	}
	return nil
}

// DeleteMatch removes a match. Its results are removed with it, because
// match_results is declared with ON DELETE CASCADE.
func (s *Store) DeleteMatch(ctx context.Context, matchID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM matches WHERE id = ?`, matchID)
	if err != nil {
		return fmt.Errorf("delete match %d: %w", matchID, err)
	}
	deleted, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete match %d: %w", matchID, err)
	}
	if deleted == 0 {
		return ErrMatchNotFound
	}
	return nil
}
