package leaderboard

import "slices"

// GamePoints is the score for finishing at placement in a match with the given
// number of players: 12 × (players − placement) / (players − 1).
// The winner always gets 12 and last place 0, so every match counts the same.
//
//	2 players: 12, 0
//	3 players: 12, 6, 0
//	4 players: 12, 8, 4, 0
//	5 players: 12, 9, 6, 3, 0
func GamePoints(players int, placement int) int {
	if players < 2 {
		return 0
	}
	return 12 * (players - placement) / (players - 1)
}

// beats reports whether a finished ahead of b: more VPs, or equal VPs and more credits.
func beats(a MatchResult, b MatchResult) bool {
	if a.VictoryPoints != b.VictoryPoints {
		return a.VictoryPoints > b.VictoryPoints
	}
	return a.Credits > b.Credits
}

// ScoreMatch fills in Placement and GamePoints for every result of one match,
// using only VictoryPoints and Credits. It returns a copy in the same order as
// the input.
//
// A player's placement is 1 + the number of players who beat them, so exact
// ties (same VPs and credits) share a placement: 1st, 2nd, 2nd, 4th.
func ScoreMatch(results []MatchResult) []MatchResult {
	scored := slices.Clone(results)

	for i := range scored {
		placement := 1
		for _, other := range scored {
			if beats(other, scored[i]) {
				placement++
			}
		}

		scored[i].Placement = placement
		scored[i].GamePoints = GamePoints(len(scored), placement)
	}

	return scored
}
