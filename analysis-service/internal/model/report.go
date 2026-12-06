package model

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("report not found")

const (
	StatusPassed = "passed"
	StatusFailed = "failed"
)

type Check struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type Report struct {
	SubmissionID string    `json:"submission_id"`
	Student      string    `json:"student"`
	AssignmentID string    `json:"assignment_id"`
	FileName     string    `json:"file_name"`
	Status       string    `json:"status"`
	Success      bool      `json:"success"`
	Checks       []Check   `json:"checks"`
	CreatedAt    time.Time `json:"created_at"`
}

type AnalyzeRequest struct {
	SubmissionID string `json:"submission_id"`
	Student      string `json:"student"`
	AssignmentID string `json:"assignment_id"`
	FileName     string `json:"file_name"`
}

type AssignmentSummary struct {
	AssignmentID string   `json:"assignment_id"`
	Total        int      `json:"total"`
	Passed       int      `json:"passed"`
	Failed       int      `json:"failed"`
	Reports      []Report `json:"reports"`
}
