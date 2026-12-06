package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"time"

	_ "modernc.org/sqlite"
)

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

type Store struct {
	db *sql.DB
}

func NewStore(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", path)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS links (
		code       TEXT PRIMARY KEY,
		target     TEXT NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`,
	`ALTER TABLE links ADD COLUMN clicks INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE links ADD COLUMN last_clicked_at DATETIME`,
}

func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return fmt.Errorf("failed to read schema version: %w", err)
	}

	for i, stmt := range migrations[version:] {
		next := version + i + 1
		if err := applyMigration(db, next, stmt); err != nil {
			return fmt.Errorf("migration %d failed: %w", next, err)
		}
	}
	return nil
}

func applyMigration(db *sql.DB, version int, stmt string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(stmt); err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, version)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Save(ctx context.Context, target string) (string, error) {
	for attempt := 0; attempt < 5; attempt++ {
		code := randomCode(6)

		res, err := s.db.ExecContext(ctx,
			`INSERT INTO links (code, target) VALUES (?, ?)
			 ON CONFLICT(code) DO NOTHING`,
			code, target)
		if err != nil {
			return "", fmt.Errorf("failed to save link: %w", err)
		}

		n, err := res.RowsAffected()
		if err != nil {
			return "", err
		}
		if n == 1 {
			return code, nil
		}
	}
	return "", errors.New("failed to generate a unique code")
}

func (s *Store) Resolve(ctx context.Context, code string) (string, bool, error) {
	var target string

	err := s.db.QueryRowContext(ctx,
		`UPDATE links
		    SET clicks = clicks + 1,
		        last_clicked_at = CURRENT_TIMESTAMP
		  WHERE code = ?
		RETURNING target`, code,
	).Scan(&target)

	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("failed to read link: %w", err)
	}
	return target, true, nil
}

type LinkStats struct {
	Code      string    `json:"code"`
	Target    string    `json:"target"`
	Clicks    int64     `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`

	LastClickedAt *time.Time `json:"last_clicked_at"`
}

func (s *Store) Stats(ctx context.Context, code string) (LinkStats, bool, error) {
	var st LinkStats
	var lastClicked sql.NullTime

	err := s.db.QueryRowContext(ctx,
		`SELECT code, target, clicks, created_at, last_clicked_at
		   FROM links WHERE code = ?`, code,
	).Scan(&st.Code, &st.Target, &st.Clicks, &st.CreatedAt, &lastClicked)

	if errors.Is(err, sql.ErrNoRows) {
		return LinkStats{}, false, nil
	}
	if err != nil {
		return LinkStats{}, false, fmt.Errorf("failed to read stats: %w", err)
	}

	if lastClicked.Valid {
		st.LastClickedAt = &lastClicked.Time
	}
	return st, true, nil
}
