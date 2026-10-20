package store

import (
	"context"
	"fmt"

	"terramars-leaderboard/internal/leaderboard"
)

// Data is everything the leaderboard pages need.
type Data struct {
	Players []leaderboard.Player
	Matches []leaderboard.Match
	Results []leaderboard.MatchResult
}

// LoadAll reads all players, matches and results.
func (s *Store) LoadAll(ctx context.Context) (Data, error) {
	players, err := s.Players(ctx)
	if err != nil {
		return Data{}, err
	}

	matches, err := s.Matches(ctx)
	if err != nil {
		return Data{}, err
	}

	results, err := s.Results(ctx)
	if err != nil {
		return Data{}, err
	}

	return Data{Players: players, Matches: matches, Results: results}, nil
}

// UsedCorporations returns every corporation saved in a match, A→Z.
func (s *Store) UsedCorporations(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT DISTINCT corporation FROM match_results WHERE corporation <> '' ORDER BY corporation`)
	if err != nil {
		return nil, fmt.Errorf("query corporations: %w", err)
	}
	defer rows.Close()

	corporations := []string{}
	for rows.Next() {
		var corporation string
		err := rows.Scan(&corporation)
		if err != nil {
			return nil, fmt.Errorf("scan corporation: %w", err)
		}
		corporations = append(corporations, corporation)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read corporations: %w", err)
	}
	return corporations, nil
}

func (s *Store) Players(ctx context.Context) ([]leaderboard.Player, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name FROM players ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query players: %w", err)
	}
	defer rows.Close()

	players := []leaderboard.Player{}
	for rows.Next() {
		var player leaderboard.Player
		err := rows.Scan(&player.ID, &player.Name)
		if err != nil {
			return nil, fmt.Errorf("scan player: %w", err)
		}
		players = append(players, player)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read players: %w", err)
	}
	return players, nil
}

func (s *Store) Matches(ctx context.Context) ([]leaderboard.Match, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, date_played FROM matches ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query matches: %w", err)
	}
	defer rows.Close()

	matches := []leaderboard.Match{}
	for rows.Next() {
		var match leaderboard.Match
		err := rows.Scan(&match.ID, &match.DatePlayed)
		if err != nil {
			return nil, fmt.Errorf("scan match: %w", err)
		}
		matches = append(matches, match)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read matches: %w", err)
	}
	return matches, nil
}

func (s *Store) Results(ctx context.Context) ([]leaderboard.MatchResult, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT match_id, player_id, alias, corporation, placement, victory_points, credits, game_points
		FROM match_results
		ORDER BY match_id, player_id`)
	if err != nil {
		return nil, fmt.Errorf("query results: %w", err)
	}
	defer rows.Close()

	results := []leaderboard.MatchResult{}
	for rows.Next() {
		var r leaderboard.MatchResult
		err := rows.Scan(&r.MatchID, &r.PlayerID, &r.Alias, &r.Corporation,
			&r.Placement, &r.VictoryPoints, &r.Credits, &r.GamePoints)
		if err != nil {
			return nil, fmt.Errorf("scan result: %w", err)
		}
		results = append(results, r)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("read results: %w", err)
	}
	return results, nil
}
