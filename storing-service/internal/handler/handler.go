package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"strings"

	"vyshbuild/storing-service/internal/model"
	"vyshbuild/storing-service/internal/service"
)

const (
	maxUploadSizeMB = 20
	maxUploadSize   = maxUploadSizeMB << 20
	// части multipart-формы больше этого объема сохраняются во временные файлы на диске
	multipartMemoryLimit = 1 << 20
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", h.upload)
	mux.HandleFunc("GET /submissions/{id}", h.get)
	mux.HandleFunc("GET /submissions/{id}/file", h.download)
	return mux
}

func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(multipartMemoryLimit); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("файл слишком большой, максимум %d МБ", maxUploadSizeMB))
			return
		}
		writeError(w, http.StatusBadRequest, "ожидается multipart/form-data с полями student, assignment_id и file")
		return
	}
	defer r.MultipartForm.RemoveAll()

	student := strings.TrimSpace(r.FormValue("student"))
	assignmentID := strings.TrimSpace(r.FormValue("assignment_id"))
	if student == "" || assignmentID == "" {
		writeError(w, http.StatusBadRequest, "поля student и assignment_id обязательны")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "не передан файл в поле file")
		return
	}
	defer file.Close()

	sub, err := h.svc.Save(r.Context(), student, assignmentID, header.Filename, file)
	if err != nil {
		log.Printf("upload: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось сохранить файл")
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	sub, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeGetError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

func (h *Handler) download(w http.ResponseWriter, r *http.Request) {
	sub, f, err := h.svc.OpenFile(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeGetError(w, err)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": sub.FileName}))
	http.ServeContent(w, r, sub.FileName, sub.CreatedAt, f)
}

func (h *Handler) writeGetError(w http.ResponseWriter, err error) {
	if errors.Is(err, model.ErrNotFound) {
		writeError(w, http.StatusNotFound, "сдача не найдена")
		return
	}
	log.Printf("get submission: %v", err)
	writeError(w, http.StatusInternalServerError, "не удалось получить сдачу")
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
