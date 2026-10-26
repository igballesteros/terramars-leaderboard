package store

import (
	"context"
	"testing"
	"time"
)

// newTestSession creates the admin and one session for it, created at now.
func newTestSession(t *testing.T, s *Store, now time.Time) string {
	t.Helper()
	ctx := context.Background()
	if err := s.EnsureAdmin(ctx, "boss", "secret"); err != nil {
		t.Fatalf("EnsureAdmin: %v", err)
	}
	id, ok, err := s.CheckAdminLogin(ctx, "boss", "secret")
	if err != nil || !ok {
		t.Fatalf("CheckAdminLogin: ok=%v err=%v", ok, err)
	}
	token, err := s.CreateSession(ctx, id, now)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	return token
}

func TestSessionValid(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	start := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	token := newTestSession(t, s, start)

	tests := []struct {
		name  string
		token string
		now   time.Time
		want  bool
	}{
		{"just created", token, start, true},
		{"one second before expiry", token, start.Add(SessionLength - time.Second), true},
		{"exactly at expiry", token, start.Add(SessionLength), false},
		{"after expiry", token, start.Add(SessionLength + time.Hour), false},
		{"unknown token", "not-a-real-token", start, false},
		{"empty token", "", start, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.SessionValid(ctx, tt.token, tt.now)
			if err != nil {
				t.Fatalf("SessionValid: %v", err)
			}
			if got != tt.want {
				t.Errorf("SessionValid = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCreateSessionGivesDifferentTokens(t *testing.T) {
	s := openTestStore(t)
	now := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	first := newTestSession(t, s, now)
	second := newTestSession(t, s, now)
	if first == second {
		t.Errorf("two sessions got the same token %q", first)
	}
}

func TestCreateSessionDeletesExpired(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	start := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	newTestSession(t, s, start)

	// A login 8 days later should remove the first, expired session.
	newTestSession(t, s, start.Add(8*24*time.Hour))

	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&count); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if count != 1 {
		t.Errorf("got %d sessions, want 1", count)
	}
}

func TestDeleteSession(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t)
	now := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	token := newTestSession(t, s, now)

	if err := s.DeleteSession(ctx, token); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	valid, err := s.SessionValid(ctx, token, now)
	if err != nil {
		t.Fatalf("SessionValid: %v", err)
	}
	if valid {
		t.Errorf("session is still valid after DeleteSession")
	}

	// Deleting it again (e.g. logging out twice) is fine.
	if err := s.DeleteSession(ctx, token); err != nil {
		t.Errorf("second DeleteSession: %v", err)
	}
}
