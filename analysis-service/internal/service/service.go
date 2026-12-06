package service

import (
	"context"
	"fmt"
	"time"

	"vyshbuild/analysis-service/internal/analyzer"
	"vyshbuild/analysis-service/internal/model"
)

type Repository interface {
	Save(ctx context.Context, rep model.Report) error
	Get(ctx context.Context, submissionID string) (model.Report, error)
	ListByAssignment(ctx context.Context, assignmentID string) ([]model.Report, error)
}

type FileLoader interface {
	DownloadFile(ctx context.Context, submissionID string) ([]byte, error)
}

type Service struct {
	repo  Repository
	files FileLoader
}

func New(repo Repository, files FileLoader) *Service {
	return &Service{repo: repo, files: files}
}

func (s *Service) CreateReport(ctx context.Context, req model.AnalyzeRequest) (model.Report, error) {
	data, err := s.files.DownloadFile(ctx, req.SubmissionID)
	if err != nil {
		return model.Report{}, fmt.Errorf("download file of submission %s: %w", req.SubmissionID, err)
	}

	res := analyzer.Analyze(req.FileName, data)
	status := model.StatusFailed
	if res.Success {
		status = model.StatusPassed
	}

	rep := model.Report{
		SubmissionID: req.SubmissionID,
		Student:      req.Student,
		AssignmentID: req.AssignmentID,
		FileName:     req.FileName,
		Status:       status,
		Success:      res.Success,
		Checks:       res.Checks,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.repo.Save(ctx, rep); err != nil {
		return model.Report{}, fmt.Errorf("save report of submission %s: %w", rep.SubmissionID, err)
	}
	return rep, nil
}

func (s *Service) GetReport(ctx context.Context, submissionID string) (model.Report, error) {
	return s.repo.Get(ctx, submissionID)
}

func (s *Service) AssignmentSummary(ctx context.Context, assignmentID string) (model.AssignmentSummary, error) {
	reports, err := s.repo.ListByAssignment(ctx, assignmentID)
	if err != nil {
		return model.AssignmentSummary{}, fmt.Errorf("list reports of assignment %s: %w", assignmentID, err)
	}

	sum := model.AssignmentSummary{AssignmentID: assignmentID, Total: len(reports), Reports: reports}
	for _, r := range reports {
		if r.Success {
			sum.Passed++
		} else {
			sum.Failed++
		}
	}
	return sum, nil
}
