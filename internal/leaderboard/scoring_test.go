package leaderboard

import (
	"fmt"
	"slices"
	"testing"
)

func TestGamePoints(t *testing.T) {
	tests := []struct {
		players int
		want    []int // points for placement 1, 2, 3, ...
	}{
		{2, []int{12, 0}},
		{3, []int{12, 6, 0}},
		{4, []int{12, 8, 4, 0}},
		{5, []int{12, 9, 6, 3, 0}},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d players", tt.players), func(t *testing.T) {
			got := []int{}
			for placement := 1; placement <= tt.players; placement++ {
				got = append(got, GamePoints(tt.players, placement))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScoreMatch(t *testing.T) {
	type score struct{ Placement, GamePoints int }

	tests := []struct {
		name    string
		results []MatchResult
		want    []score // same order as results
	}{
		{
			name: "input order is kept",
			results: []MatchResult{
				{VictoryPoints: 60},
				{VictoryPoints: 90},
				{VictoryPoints: 75},
			},
			want: []score{{3, 0}, {1, 12}, {2, 6}},
		},
		{
			name: "equal VPs broken by credits",
			results: []MatchResult{
				{VictoryPoints: 80, Credits: 10},
				{VictoryPoints: 80, Credits: 30},
			},
			want: []score{{2, 0}, {1, 12}},
		},
		{
			name: "exact tie shares the placement",
			results: []MatchResult{
				{VictoryPoints: 90, Credits: 5},
				{VictoryPoints: 70, Credits: 20},
				{VictoryPoints: 70, Credits: 20},
				{VictoryPoints: 50, Credits: 99},
			},
			want: []score{{1, 12}, {2, 8}, {2, 8}, {4, 0}},
		},
		{
			name: "tie for first",
			results: []MatchResult{
				{VictoryPoints: 100, Credits: 1},
				{VictoryPoints: 100, Credits: 1},
				{VictoryPoints: 40},
			},
			want: []score{{1, 12}, {1, 12}, {3, 0}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := []score{}
			for _, r := range ScoreMatch(tt.results) {
				got = append(got, score{r.Placement, r.GamePoints})
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScoreMatchAgreesWithFixtures(t *testing.T) {
	// The fixtures are all 5-player games, where formula B gives 12/9/6/3/0,
	// so scoring them again must reproduce the stored values exactly.
	for _, match := range matches {
		results := ResultsForMatch(match.ID, matchResults)

		for i, scored := range ScoreMatch(results) {
			if scored != results[i] {
				t.Errorf("match %d: got %+v, want %+v", match.ID, scored, results[i])
			}
		}
	}
}

func TestScoreMatchDoesNotMutateInput(t *testing.T) {
	results := []MatchResult{{VictoryPoints: 10}, {VictoryPoints: 20}}

	ScoreMatch(results)

	if results[0].Placement != 0 || results[0].GamePoints != 0 {
		t.Errorf("input was changed: %+v", results[0])
	}
}
