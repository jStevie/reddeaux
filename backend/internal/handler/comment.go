package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
	"github.com/reddeaux/reddeaux/internal/service"
)

type CommentHandler struct {
	comments *service.CommentService
}

func NewComments(comments *service.CommentService) *CommentHandler {
	return &CommentHandler{comments: comments}
}

func (h *CommentHandler) Tree(w http.ResponseWriter, r *http.Request) {
	comments, err := h.comments.Tree(r.Context(), chi.URLParam(r, "postID"), optionalUser(r))
	if err != nil {
		writeCommentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": comments})
}

func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	var request models.CreateCommentRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	comment, err := h.comments.Create(r.Context(), chi.URLParam(r, "postID"), session.User, request)
	if err != nil {
		writeCommentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, comment)
}

func (h *CommentHandler) Vote(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	var request models.VoteRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	comment, err := h.comments.Vote(r.Context(), chi.URLParam(r, "commentID"), request.Direction, session.User)
	if err != nil {
		writeCommentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, comment)
}

func writeCommentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "post or comment not found")
	case errors.Is(err, service.ErrPostLocked), errors.Is(err, service.ErrCommunityPermission):
		writeError(w, http.StatusForbidden, err.Error())
	default:
		writeError(w, http.StatusBadRequest, err.Error())
	}
}
