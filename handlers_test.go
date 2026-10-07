package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlers(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    []string
		notWant []string
	}{
		{
			name:    "latest match",
			handler: latestMatchPage,
			want:    []string{"Latest Match Played", "20260404", "Uchiha"},
		},
		{
			name:    "lifetime vps",
			handler: lifetimeVpsPage,
			want:    []string{"Lifetime VPs Leaderboard", "20260404", "Niejo"},
			notWant: []string{"todays date"},
		},
		{
			name:    "lifetime placements",
			handler: lifetimePlacementsPage,
			want:    []string{"Overall Placements Leaderboard", "20260404", "Uchiha"},
			notWant: []string{"Todays date"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tt.handler(rec, httptest.NewRequest(http.MethodGet, "/", nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("got status %d, want 200", rec.Code)
			}
			body := rec.Body.String()
			for _, s := range tt.want {
				if !strings.Contains(body, s) {
					t.Errorf("body missing %q", s)
				}
			}
			for _, s := range tt.notWant {
				if strings.Contains(body, s) {
					t.Errorf("body should not contain %q", s)
				}
			}
		})
	}
}
