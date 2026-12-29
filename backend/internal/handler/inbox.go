package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/service"
)

type InboxHandler struct {
	inbox *service.InboxService
}

func NewInbox(inbox *service.InboxService) *InboxHandler {
	return &InboxHandler{inbox: inbox}
}

func (h *InboxHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.inbox.Notifications(r.Context(), optionalUser(r), r.URL.Query().Get("unread") == "true")
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notifications": items})
}

func (h *InboxHandler) UnreadCount(w http.ResponseWriter, r *http.Request) {
	notifications, messages, err := h.inbox.UnreadCounts(r.Context(), optionalUser(r))
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"notifications": notifications, "messages": messages})
}

func (h *InboxHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	if err := h.inbox.MarkRead(r.Context(), optionalUser(r), chi.URLParam(r, "notificationID")); err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *InboxHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	if err := h.inbox.MarkAllRead(r.Context(), optionalUser(r)); err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *InboxHandler) Conversations(w http.ResponseWriter, r *http.Request) {
	items, err := h.inbox.Conversations(r.Context(), optionalUser(r))
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversations": items})
}

func (h *InboxHandler) Thread(w http.ResponseWriter, r *http.Request) {
	items, err := h.inbox.Thread(r.Context(), optionalUser(r), chi.URLParam(r, "username"))
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": items})
}

func (h *InboxHandler) Send(w http.ResponseWriter, r *http.Request) {
	var request models.SendMessageRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	message, err := h.inbox.Send(r.Context(), optionalUser(r), request)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, message)
}
