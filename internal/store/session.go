package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// SessionLength is how long a login lasts.
const SessionLength = 7 * 24 * time.Hour

// CreateSession starts a new login for the admin and returns its token, which
// goes in the session cookie. It also deletes sessions that have expired.
// now is passed in (instead of calling time.Now) so tests can control time.
func (s *Store) CreateSession(ctx context.Context, adminID int64, now time.Time) (string, error) {
	// rand.Text returns a random string with 128 bits of randomness from
	// crypto/rand, so tokens can't be guessed.
	token := rand.Text()
	expiresAt := now.Add(SessionLength).Unix()

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token, admin_id, expires_at) VALUES (?, ?, ?)`,
		token, adminID, expiresAt)
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	_, err = s.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE expires_at <= ?`, now.Unix())
	if err != nil {
		return "", fmt.Errorf("delete expired sessions: %w", err)
	}
	return token, nil
}

// SessionValid reports whether token belongs to a session that hasn't expired.
func (s *Store) SessionValid(ctx context.Context, token string, now time.Time) (bool, error) {
	var found int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM sessions WHERE token = ? AND expires_at > ?`, token, now.Unix()).
		Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check session: %w", err)
	}
	return true, nil
}

// DeleteSession ends a login. Deleting a token that doesn't exist is not an error.
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = ?`, token)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
