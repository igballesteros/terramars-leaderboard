package store

import (
	"context"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestEnsureAdmin(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)

	// storedHash fails the test unless there is exactly one admin row.
	storedHash := func() string {
		t.Helper()
		var count int
		var hash string
		err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(*), MAX(password_hash) FROM admins WHERE username = ?`, "boss").
			Scan(&count, &hash)
		if err != nil {
			t.Fatalf("read admin: %v", err)
		}
		if count != 1 {
			t.Fatalf("got %d admin rows, want 1", count)
		}
		return hash
	}
	matches := func(hash, password string) bool {
		return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
	}

	if err := s.EnsureAdmin(ctx, "boss", "first"); err != nil {
		t.Fatalf("EnsureAdmin first: %v", err)
	}
	if hash := storedHash(); !matches(hash, "first") {
		t.Errorf("password %q does not match the stored hash", "first")
	}

	// A second call with a new password updates the same row.
	if err := s.EnsureAdmin(ctx, "boss", "second"); err != nil {
		t.Fatalf("EnsureAdmin second: %v", err)
	}
	hash := storedHash()
	if hash == "second" {
		t.Errorf("the plain password was stored")
	}
	if !matches(hash, "second") {
		t.Errorf("password %q does not match the stored hash", "second")
	}
	if matches(hash, "first") {
		t.Errorf("old password %q still matches", "first")
	}
}
