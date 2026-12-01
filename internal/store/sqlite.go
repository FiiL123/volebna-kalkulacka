package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"

	_ "modernc.org/sqlite"
)

var ErrDuplicate = errors.New("browser already contributed")
var ErrWithdrawn = errors.New("contribution withdrawn")

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, statement := range []string{
		"PRAGMA secure_delete = ON",
		`CREATE TABLE IF NOT EXISTS submissions (
			receipt_hash BLOB PRIMARY KEY NOT NULL,
			version TEXT,
			answers BLOB,
			CHECK ((version IS NULL) = (answers IS NULL))
		)`,
	} {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, err
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) SaveSubmission(ctx context.Context, receipt []byte, version string, answers []string) error {
	hash := sha256.Sum256(receipt)
	body, err := json.Marshal(answers)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO submissions VALUES (?, ?, ?)
		ON CONFLICT(receipt_hash) DO NOTHING`, hash[:], version, body)
	if err != nil {
		return err
	}
	var storedVersion sql.NullString
	var storedBody []byte
	err = tx.QueryRowContext(ctx, "SELECT version, answers FROM submissions WHERE receipt_hash = ?", hash[:]).Scan(&storedVersion, &storedBody)
	if err != nil {
		return err
	}
	if !storedVersion.Valid {
		return ErrWithdrawn
	}
	if storedVersion.String != version || !bytes.Equal(storedBody, body) {
		return ErrDuplicate
	}
	return tx.Commit()
}

func (s *Store) WithdrawSubmission(ctx context.Context, receipt []byte) error {
	hash := sha256.Sum256(receipt)
	// Reserve the receipt even when the withdrawal arrives before an in-flight submission.
	_, err := s.db.ExecContext(ctx, `INSERT INTO submissions VALUES (?, NULL, NULL)
		ON CONFLICT(receipt_hash) DO UPDATE SET version = NULL, answers = NULL`, hash[:])
	return err
}

func (s *Store) ReadSubmissions(ctx context.Context, version string) ([][]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT answers FROM submissions WHERE version = ?", version)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var submissions [][]string
	for rows.Next() {
		var body []byte
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		var answers []string
		if err := json.Unmarshal(body, &answers); err != nil {
			return nil, err
		}
		submissions = append(submissions, answers)
	}
	return submissions, rows.Err()
}
