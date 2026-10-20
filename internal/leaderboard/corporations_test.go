package leaderboard

import (
	"slices"
	"testing"
)

func TestCorporations(t *testing.T) {
	got := Corporations([]string{"ecoline", "Fan Corp", "", "fan corp"})

	// Official names keep their spelling, and case-only duplicates are dropped.
	if n := len(got); n != len(OfficialCorporations)+1 {
		t.Errorf("got %d corporations, want %d (official + Fan Corp)", n, len(OfficialCorporations)+1)
	}
	for _, want := range []string{"Ecoline", "Fan Corp"} {
		if !slices.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, unwanted := range []string{"ecoline", "fan corp", ""} {
		if slices.Contains(got, unwanted) {
			t.Errorf("should not contain %q", unwanted)
		}
	}

	if got[0] != "Aphrodite" {
		t.Errorf("first is %q, want Aphrodite (sorted A→Z)", got[0])
	}
}

func TestFindCorporation(t *testing.T) {
	corporations := []string{"Ecoline", "Tharsis Republic"}

	tests := []struct {
		name   string
		want   string
		wantOK bool
	}{
		{"Ecoline", "Ecoline", true},
		{"tharsis republic", "Tharsis Republic", true},
		{"Tharsis Repulic", "", false},
	}
	for _, tt := range tests {
		got, ok := FindCorporation(corporations, tt.name)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("FindCorporation(%q) = %q, %v; want %q, %v", tt.name, got, ok, tt.want, tt.wantOK)
		}
	}
}
