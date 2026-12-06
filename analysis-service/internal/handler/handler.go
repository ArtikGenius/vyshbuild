package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"vyshbuild/analysis-service/internal/model"
	"vyshbuild/analysis-service/internal/service"
	"vyshbuild/analysis-service/internal/storeclient"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /reports", h.createReport)
	mux.HandleFunc("GET /submissions/{id}/report", h.getReport)
	mux.HandleFunc("GET /assignments/{id}/reports", h.assignmentReports)
	return mux
}

func (h *Handler) createReport(w http.ResponseWriter, r *http.Request) {
	var req model.AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	if req.SubmissionID == "" || req.Student == "" || req.AssignmentID == "" || req.FileName == "" {
		writeError(w, http.StatusBadRequest, "поля submission_id, student, assignment_id и file_name обязательны")
		return
	}

	rep, err := h.svc.CreateReport(r.Context(), req)
	switch {
	case err == nil:
		writeJSON(w, http.StatusCreated, rep)
	case errors.Is(err, storeclient.ErrUnavailable):
		log.Printf("create report: %v", err)
		writeError(w, http.StatusServiceUnavailable, "сервис хранения файлов недоступен, не удалось получить файл для проверки")
	case errors.Is(err, storeclient.ErrFileNotFound):
		writeError(w, http.StatusNotFound, "файл сдачи не найден в хранилище")
	default:
		log.Printf("create report: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось выполнить проверку")
	}
}

func (h *Handler) getReport(w http.ResponseWriter, r *http.Request) {
	rep, err := h.svc.GetReport(r.Context(), r.PathValue("id"))
	if errors.Is(err, model.ErrNotFound) {
		writeError(w, http.StatusNotFound, "отчет по сдаче не найден")
		return
	}
	if err != nil {
		log.Printf("get report: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось получить отчет")
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (h *Handler) assignmentReports(w http.ResponseWriter, r *http.Request) {
	sum, err := h.svc.AssignmentSummary(r.Context(), r.PathValue("id"))
	if err != nil {
		log.Printf("assignment reports: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось получить отчеты по заданию")
		return
	}
	writeJSON(w, http.StatusOK, sum)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
