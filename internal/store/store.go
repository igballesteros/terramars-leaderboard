package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // registers the "sqlite" driver with database/sql
)

// schema creates the tables if they don't exist yet, so Open is safe to run
// on every start. Dates are ISO 8601 text ("2026-04-04").
const schema = `
CREATE TABLE IF NOT EXISTS players (
	id   INTEGER PRIMARY KEY,
	name TEXT    NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS matches (
	id          INTEGER PRIMARY KEY,
	date_played TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS match_results (
	match_id       INTEGER NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
	player_id      INTEGER NOT NULL REFERENCES players(id),
	alias          TEXT    NOT NULL DEFAULT '',
	corporation    TEXT    NOT NULL DEFAULT '',
	placement      INTEGER NOT NULL,
	victory_points INTEGER NOT NULL,
	credits        INTEGER NOT NULL,
	game_points    INTEGER NOT NULL,
	PRIMARY KEY (match_id, player_id)
);

CREATE TABLE IF NOT EXISTS admins (
	id            INTEGER PRIMARY KEY,
	username      TEXT    NOT NULL UNIQUE,
	password_hash TEXT    NOT NULL
);

-- expires_at is Unix seconds, so checking expiry is a number comparison.
CREATE TABLE IF NOT EXISTS sessions (
	token      TEXT    PRIMARY KEY,
	admin_id   INTEGER NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL
);
`

// Store is the only code that talks to the database.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite file at path and makes sure the tables exist.
func Open(path string) (*Store, error) {
	// Settings applied to every connection:
	//   foreign_keys(1)     enforce the REFERENCES rules (SQLite has them off by default)
	//   busy_timeout(5000)  wait up to 5s instead of failing when another write is in progress
	//   journal_mode(WAL)   let pages be read while a write is happening
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create tables in %s: %w", path, err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
