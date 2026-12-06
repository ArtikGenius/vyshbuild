package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"

	"vyshbuild/analysis-service/internal/model"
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

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS reports (
		submission_id TEXT PRIMARY KEY,
		student       TEXT NOT NULL,
		assignment_id TEXT NOT NULL,
		file_name     TEXT NOT NULL,
		status        TEXT NOT NULL,
		success       BOOLEAN NOT NULL,
		checks        TEXT NOT NULL,
		created_at    DATETIME NOT NULL
	)`)
	if err == nil {
		_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_reports_assignment ON reports(assignment_id)`)
	}
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create schema in %s: %w", path, err)
	}
	return &SQLite{db: db}, nil
}

func (r *SQLite) Close() error {
	return r.db.Close()
}

// Save - если отчет по сдаче уже есть, он перезаписывается (повторная проверка)
func (r *SQLite) Save(ctx context.Context, rep model.Report) error {
	checks, err := json.Marshal(rep.Checks)
	if err != nil {
		return fmt.Errorf("encode checks: %w", err)
	}
	_, err = r.db.ExecContext(ctx,
		`INSERT OR REPLACE INTO reports
		 (submission_id, student, assignment_id, file_name, status, success, checks, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		rep.SubmissionID, rep.Student, rep.AssignmentID, rep.FileName,
		rep.Status, rep.Success, string(checks), rep.CreatedAt)
	return err
}

const selectReport = `SELECT submission_id, student, assignment_id, file_name, status, success, checks, created_at FROM reports`

func (r *SQLite) Get(ctx context.Context, submissionID string) (model.Report, error) {
	row := r.db.QueryRowContext(ctx, selectReport+` WHERE submission_id = ?`, submissionID)
	rep, err := scanReport(row)
	if errors.Is(err, sql.ErrNoRows) {
		return rep, fmt.Errorf("%w: submission_id=%s", model.ErrNotFound, submissionID)
	}
	return rep, err
}

func (r *SQLite) ListByAssignment(ctx context.Context, assignmentID string) ([]model.Report, error) {
	rows, err := r.db.QueryContext(ctx, selectReport+` WHERE assignment_id = ? ORDER BY created_at`, assignmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reports := []model.Report{}
	for rows.Next() {
		rep, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		reports = append(reports, rep)
	}
	return reports, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanReport(s scanner) (model.Report, error) {
	var rep model.Report
	var checks string
	err := s.Scan(&rep.SubmissionID, &rep.Student, &rep.AssignmentID, &rep.FileName,
		&rep.Status, &rep.Success, &checks, &rep.CreatedAt)
	if err != nil {
		return rep, err
	}
	if err := json.Unmarshal([]byte(checks), &rep.Checks); err != nil {
		return rep, fmt.Errorf("decode checks of report %s: %w", rep.SubmissionID, err)
	}
	return rep, nil
}
