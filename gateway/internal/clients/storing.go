package clients

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"
)

const storingService = "сервис хранения файлов"

type Submission struct {
	ID           string    `json:"id"`
	Student      string    `json:"student"`
	AssignmentID string    `json:"assignment_id"`
	FileName     string    `json:"file_name"`
	FileSize     int64     `json:"file_size"`
	CreatedAt    time.Time `json:"created_at"`
}

type StoringClient struct {
	baseURL string
	http    *http.Client
}

func NewStoringClient(baseURL string) *StoringClient {
	return &StoringClient{baseURL: baseURL, http: newHTTPClient()}
}

// Upload - пересылает multipart запрос клиента в storing как есть
func (c *StoringClient) Upload(ctx context.Context, body io.Reader, size int64, contentType string) (Submission, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/submissions", body)
	if err != nil {
		return Submission{}, err
	}
	req.ContentLength = size
	req.Header.Set("Content-Type", contentType)

	var sub Submission
	err = sendJSON(c.http, storingService, req, &sub)
	return sub, err
}

func (c *StoringClient) Get(ctx context.Context, id string) (Submission, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/submissions/"+url.PathEscape(id), nil)
	if err != nil {
		return Submission{}, err
	}
	var sub Submission
	err = sendJSON(c.http, storingService, req, &sub)
	return sub, err
}

// DownloadFile - возвращает ответ storing целиком, тело закрывает тот, кто вызвал
func (c *StoringClient) DownloadFile(ctx context.Context, id string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/submissions/"+url.PathEscape(id)+"/file", nil)
	if err != nil {
		return nil, err
	}
	return send(c.http, storingService, req)
}
