package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

const analysisService = "сервис анализа"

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

type AssignmentSummary struct {
	AssignmentID string   `json:"assignment_id"`
	Total        int      `json:"total"`
	Passed       int      `json:"passed"`
	Failed       int      `json:"failed"`
	Reports      []Report `json:"reports"`
}

type AnalysisClient struct {
	baseURL string
	http    *http.Client
}

func NewAnalysisClient(baseURL string) *AnalysisClient {
	return &AnalysisClient{baseURL: baseURL, http: newHTTPClient()}
}

func (c *AnalysisClient) CreateReport(ctx context.Context, sub Submission) (Report, error) {
	body, err := json.Marshal(map[string]string{
		"submission_id": sub.ID,
		"student":       sub.Student,
		"assignment_id": sub.AssignmentID,
		"file_name":     sub.FileName,
	})
	if err != nil {
		return Report{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/reports", bytes.NewReader(body))
	if err != nil {
		return Report{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	var rep Report
	err = sendJSON(c.http, analysisService, req, &rep)
	return rep, err
}

func (c *AnalysisClient) GetReport(ctx context.Context, submissionID string) (Report, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+"/submissions/"+url.PathEscape(submissionID)+"/report", nil)
	if err != nil {
		return Report{}, err
	}
	var rep Report
	err = sendJSON(c.http, analysisService, req, &rep)
	return rep, err
}

func (c *AnalysisClient) AssignmentReports(ctx context.Context, assignmentID string) (AssignmentSummary, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+"/assignments/"+url.PathEscape(assignmentID)+"/reports", nil)
	if err != nil {
		return AssignmentSummary{}, err
	}
	var sum AssignmentSummary
	err = sendJSON(c.http, analysisService, req, &sum)
	return sum, err
}
