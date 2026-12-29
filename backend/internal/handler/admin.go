package handler

import (
	"net/http"

	"github.com/reddeaux/reddeaux/internal/service"
)

type AdminHandler struct {
	settings *service.SettingsService
}

func NewAdmin(settings *service.SettingsService) *AdminHandler {
	return &AdminHandler{settings: settings}
}

func (h *AdminHandler) ListSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settings.List(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "settings unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": settings})
}

func (h *AdminHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Settings []service.SettingUpdate `json:"settings"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(request.Settings) == 0 || len(request.Settings) > 100 {
		writeError(w, http.StatusBadRequest, "settings must contain between 1 and 100 updates")
		return
	}
	if err := h.settings.Update(r.Context(), request.Settings); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
