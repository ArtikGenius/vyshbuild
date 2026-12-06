package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"vyshbuild/storing-service/internal/model"
)

type Repository interface {
	Save(ctx context.Context, s model.Submission) error
	Get(ctx context.Context, id string) (model.Submission, error)
}

type Service struct {
	repo     Repository
	filesDir string
}

func New(repo Repository, filesDir string) *Service {
	return &Service{repo: repo, filesDir: filesDir}
}

func (s *Service) Save(ctx context.Context, student, assignmentID, fileName string, content io.Reader) (model.Submission, error) {
	id := rand.Text()
	path := s.filePath(id)

	size, err := writeFile(path, content)
	if err != nil {
		return model.Submission{}, fmt.Errorf("write file of submission %s: %w", id, err)
	}

	sub := model.Submission{
		ID:           id,
		Student:      student,
		AssignmentID: assignmentID,
		FileName:     filepath.Base(fileName),
		FileSize:     size,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.repo.Save(ctx, sub); err != nil {
		os.Remove(path)
		return model.Submission{}, fmt.Errorf("save submission %s: %w", id, err)
	}
	return sub, nil
}

func (s *Service) Get(ctx context.Context, id string) (model.Submission, error) {
	return s.repo.Get(ctx, id)
}

// OpenFile - файл ищем только после того, как нашли запись в базе, поэтому id из запроса не может указывать на произвольный путь
func (s *Service) OpenFile(ctx context.Context, id string) (model.Submission, *os.File, error) {
	sub, err := s.repo.Get(ctx, id)
	if err != nil {
		return sub, nil, err
	}
	f, err := os.Open(s.filePath(sub.ID))
	if err != nil {
		return sub, nil, fmt.Errorf("open file: %w", err)
	}
	return sub, f, nil
}

func (s *Service) filePath(id string) string {
	return filepath.Join(s.filesDir, id)
}

func writeFile(path string, content io.Reader) (int64, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	size, err := io.Copy(f, content)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		return 0, err
	}
	return size, nil
}
