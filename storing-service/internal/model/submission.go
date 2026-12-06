package model

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("submission not found")

type Submission struct {
	ID           string    `json:"id"`
	Student      string    `json:"student"`
	AssignmentID string    `json:"assignment_id"`
	FileName     string    `json:"file_name"`
	FileSize     int64     `json:"file_size"`
	CreatedAt    time.Time `json:"created_at"`
}
