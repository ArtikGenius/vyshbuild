package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"

	"vyshbuild/storing-service/internal/model"
)

type SQLite struct {
	db *sql.DB
}

func NewSQLite(path string) (*SQLite, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS submissions (
		id            TEXT PRIMARY KEY,
		student       TEXT NOT NULL,
		assignment_id TEXT NOT NULL,
		file_name     TEXT NOT NULL,
		file_size     INTEGER NOT NULL,
		created_at    DATETIME NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create schema in %s: %w", path, err)
	}
	return &SQLite{db: db}, nil
}

func (r *SQLite) Close() error {
	return r.db.Close()
}

func (r *SQLite) Save(ctx context.Context, s model.Submission) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO submissions (id, student, assignment_id, file_name, file_size, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		s.ID, s.Student, s.AssignmentID, s.FileName, s.FileSize, s.CreatedAt)
	return err
}

func (r *SQLite) Get(ctx context.Context, id string) (model.Submission, error) {
	var s model.Submission
	err := r.db.QueryRowContext(ctx,
		`SELECT id, student, assignment_id, file_name, file_size, created_at
		 FROM submissions WHERE id = ?`, id).
		Scan(&s.ID, &s.Student, &s.AssignmentID, &s.FileName, &s.FileSize, &s.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return s, fmt.Errorf("%w: id=%s", model.ErrNotFound, id)
	}
	return s, err
}
