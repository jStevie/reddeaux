package handler

import (
	"encoding/json"
	"net/http"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/service"
)

type SystemHandler struct {
	system *service.SystemService
	mode   string
}

func NewSystem(system *service.SystemService, mode string) *SystemHandler {
	return &SystemHandler{system: system, mode: mode}
}

func (h *SystemHandler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, models.HealthResponse{Status: "ok", Mode: h.mode})
}

func (h *SystemHandler) Ready(w http.ResponseWriter, r *http.Request) {
	response := h.system.Readiness(r.Context())
	status := http.StatusOK
	if response.Status != "ok" {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, response)
}

func (h *SystemHandler) Status(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.system.Status(r.Context()))
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
