package store

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// EnsureAdmin creates the admin account, or updates its password if the
// username already exists. Only the bcrypt hash is stored.
func (s *Store) EnsureAdmin(ctx context.Context, username, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	// ON CONFLICT turns the insert into an update when the username exists;
	// excluded is the row we tried to insert.
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO admins (username, password_hash) VALUES (?, ?)
		ON CONFLICT (username) DO UPDATE SET password_hash = excluded.password_hash`,
		username, string(hash))
	if err != nil {
		return fmt.Errorf("save admin %s: %w", username, err)
	}
	return nil
}
