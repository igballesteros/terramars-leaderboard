package store

import (
	"context"
	"database/sql"
	"errors"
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

// CheckAdminLogin reports whether username and password belong to the admin,
// and returns the admin's ID when they do. A wrong username or a wrong
// password both give ok == false, so the login page can't tell which was wrong.
func (s *Store) CheckAdminLogin(ctx context.Context, username, password string) (adminID int64, ok bool, err error) {
	var hash string
	err = s.db.QueryRowContext(ctx,
		`SELECT id, password_hash FROM admins WHERE username = ?`, username).
		Scan(&adminID, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("find admin %s: %w", username, err)
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return 0, false, nil
	}
	return adminID, true, nil
}
