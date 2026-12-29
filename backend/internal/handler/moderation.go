package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
	"github.com/reddeaux/reddeaux/internal/service"
)

type ModerationHandler struct {
	moderation *service.ModerationService
}

func NewModeration(moderation *service.ModerationService) *ModerationHandler {
	return &ModerationHandler{moderation: moderation}
}

func (h *ModerationHandler) ReportPost(w http.ResponseWriter, r *http.Request) {
	h.report(w, r, "post", chi.URLParam(r, "postID"))
}

func (h *ModerationHandler) ReportComment(w http.ResponseWriter, r *http.Request) {
	h.report(w, r, "comment", chi.URLParam(r, "commentID"))
}

func (h *ModerationHandler) report(w http.ResponseWriter, r *http.Request, targetType, id string) {
	session, _ := SessionFromContext(r.Context())
	var request models.CreateReportRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.moderation.Report(r.Context(), targetType, id, session.User, request); err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "reported"})
}

func (h *ModerationHandler) ActPost(w http.ResponseWriter, r *http.Request) {
	h.act(w, r, "post", chi.URLParam(r, "postID"))
}

func (h *ModerationHandler) ActComment(w http.ResponseWriter, r *http.Request) {
	h.act(w, r, "comment", chi.URLParam(r, "commentID"))
}

func (h *ModerationHandler) act(w http.ResponseWriter, r *http.Request, targetType, id string) {
	session, _ := SessionFromContext(r.Context())
	var request struct {
		Note string `json:"note"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.moderation.Act(r.Context(), targetType, id, chi.URLParam(r, "action"), request.Note, session.User); err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *ModerationHandler) Reports(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	reports, err := h.moderation.Reports(r.Context(), chi.URLParam(r, "slug"), r.URL.Query().Get("status"), session.User)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": reports})
}

func (h *ModerationHandler) Resolve(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	var request models.ResolveReportRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.moderation.ResolveReport(r.Context(), chi.URLParam(r, "slug"), chi.URLParam(r, "reportID"), session.User, request); err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "resolved"})
}

func (h *ModerationHandler) Log(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	actions, err := h.moderation.Log(r.Context(), chi.URLParam(r, "slug"), session.User)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"actions": actions})
}

func writeModerationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "resource not found")
	case errors.Is(err, service.ErrCommunityPermission), errors.Is(err, service.ErrChatDisabled), errors.Is(err, service.ErrDMNotAllowed):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, repository.ErrReportExists), errors.Is(err, repository.ErrReportClosed):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusBadRequest, err.Error())
	}
}
