package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Rezaee-Erfan/log-service/internal/service"
)

type LogHandler struct {
	service *service.LogService
}

func NewLogHandler(s *service.LogService) *LogHandler {
	return &LogHandler{service: s}
}

type logRequest struct {
	Message string `json:"message"`
}

func (h *LogHandler) HandlePostLog(w http.ResponseWriter, r *http.Request) {
	var req logRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Message == "" {
		http.Error(w, "message cannot be empty", http.StatusBadRequest)
		return
	}

	// Async processing
	h.service.QueueLog(req.Message)

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte(`{"status": "queued"}`))
}
