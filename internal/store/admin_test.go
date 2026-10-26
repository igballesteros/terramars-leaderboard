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

func TestCheckAdminLogin(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	if err := s.EnsureAdmin(ctx, "boss", "secret"); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}

	tests := []struct {
		name     string
		username string
		password string
		wantOK   bool
	}{
		{"right username and password", "boss", "secret", true},
		{"wrong password", "boss", "nope", false},
		{"unknown username", "nobody", "secret", false},
		{"username in other case", "BOSS", "secret", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, ok, err := s.CheckAdminLogin(ctx, tt.username, tt.password)
			if err != nil {
				t.Fatalf("CheckAdminLogin: %v", err)
			}
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			if ok && id == 0 {
				t.Errorf("ok but admin ID is 0")
			}
		})
	}
}
