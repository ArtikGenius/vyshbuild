package handler

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"

	"vyshbuild/gateway/internal/clients"
)

//go:embed templates/card.html
var cardHTML string

var cardTmpl = template.Must(template.New("card").Parse(cardHTML))

type Handler struct {
	storing  *clients.StoringClient
	analysis *clients.AnalysisClient
}

func New(storing *clients.StoringClient, analysis *clients.AnalysisClient) *Handler {
	return &Handler{storing: storing, analysis: analysis}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", h.submit)
	mux.HandleFunc("GET /submissions/{id}", h.getSubmission)
	mux.HandleFunc("GET /submissions/{id}/file", h.downloadFile)
	mux.HandleFunc("POST /submissions/{id}/analyze", h.reanalyze)
	mux.HandleFunc("GET /submissions/{id}/report", h.getReport)
	mux.HandleFunc("GET /submissions/{id}/report/view", h.reportCard)
	mux.HandleFunc("GET /assignments/{id}/reports", h.assignmentReports)
	return mux
}

type errorResponse struct {
	Error      string              `json:"error"`
	Submission *clients.Submission `json:"submission,omitempty"`
}

type submitResponse struct {
	Submission clients.Submission `json:"submission"`
	Report     clients.Report     `json:"report"`
}

// submit - сценарий сдачи: сначала файл сохраняется в storing, потом синхронно запускается проверка в analysis
func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	sub, err := h.storing.Upload(r.Context(), r.Body, r.ContentLength, r.Header.Get("Content-Type"))
	if err != nil {
		status, msg := serviceErrorResponse(err)
		writeJSON(w, status, errorResponse{Error: msg})
		return
	}

	rep, err := h.analysis.CreateReport(r.Context(), sub)
	if err != nil {
		status, msg := serviceErrorResponse(err)
		writeJSON(w, status, errorResponse{
			Error:      "файл сохранен, но проверка не выполнена: " + msg,
			Submission: &sub,
		})
		return
	}

	writeJSON(w, http.StatusCreated, submitResponse{Submission: sub, Report: rep})
}

// reanalyze - повторная проверка уже сохраненной сдачи, например если при сдаче analysis был недоступен
func (h *Handler) reanalyze(w http.ResponseWriter, r *http.Request) {
	sub, err := h.storing.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	rep, err := h.analysis.CreateReport(r.Context(), sub)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rep)
}

func (h *Handler) getSubmission(w http.ResponseWriter, r *http.Request) {
	sub, err := h.storing.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

func (h *Handler) downloadFile(w http.ResponseWriter, r *http.Request) {
	resp, err := h.storing.DownloadFile(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	defer resp.Body.Close()

	for _, key := range []string{"Content-Type", "Content-Length", "Content-Disposition"} {
		if v := resp.Header.Get(key); v != "" {
			w.Header().Set(key, v)
		}
	}
	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("download file: %v", err)
	}
}

func (h *Handler) getReport(w http.ResponseWriter, r *http.Request) {
	rep, err := h.analysis.GetReport(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (h *Handler) reportCard(w http.ResponseWriter, r *http.Request) {
	rep, err := h.analysis.GetReport(r.Context(), r.PathValue("id"))
	if err != nil {
		status, msg := serviceErrorResponse(err)
		http.Error(w, msg, status)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := cardTmpl.Execute(w, rep); err != nil {
		log.Printf("render card: %v", err)
	}
}

func (h *Handler) assignmentReports(w http.ResponseWriter, r *http.Request) {
	sum, err := h.analysis.AssignmentReports(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

// serviceErrorResponse - переводит ошибку сервиса в понятный ответ клиенту
// сервис недоступен -> 503, сервис ответил 5xx -> 502, 503 и 4xx отдаем как есть
func serviceErrorResponse(err error) (int, string) {
	var se *clients.ServiceError
	if !errors.As(err, &se) {
		log.Printf("gateway error: %v", err)
		return http.StatusInternalServerError, "внутренняя ошибка gateway"
	}
	log.Printf("service error: %v", se)

	switch {
	case se.Status == 0:
		return http.StatusServiceUnavailable, se.Service + " недоступен, попробуйте позже"
	case se.Status == http.StatusServiceUnavailable:
		return http.StatusServiceUnavailable, fmt.Sprintf("%s: %s", se.Service, se.Message)
	case se.Status >= 500:
		return http.StatusBadGateway, fmt.Sprintf("%s вернул ошибку: %s", se.Service, se.Message)
	default:
		return se.Status, se.Message
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	status, msg := serviceErrorResponse(err)
	writeJSON(w, status, errorResponse{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}
