package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
	"github.com/reddeaux/reddeaux/internal/service"
)

type PostHandler struct {
	posts *service.PostService
}

func NewPosts(posts *service.PostService) *PostHandler {
	return &PostHandler{posts: posts}
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	var request models.CreatePostRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	post, err := h.posts.Create(r.Context(), session.User, request)
	if err != nil {
		writePostError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, post)
}

func (h *PostHandler) List(w http.ResponseWriter, r *http.Request) {
	posts, err := h.posts.List(r.Context(), models.PostListFilter{
		Community: r.URL.Query().Get("community"),
		Sort:      r.URL.Query().Get("sort"),
		TimeRange: r.URL.Query().Get("time"),
	}, optionalUser(r))
	if err != nil {
		writePostError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"posts": posts})
}

func (h *PostHandler) Get(w http.ResponseWriter, r *http.Request) {
	post, err := h.posts.Get(r.Context(), chi.URLParam(r, "postID"), optionalUser(r))
	if err != nil {
		writePostError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, post)
}

func (h *PostHandler) Vote(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	var request models.VoteRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	post, err := h.posts.Vote(r.Context(), chi.URLParam(r, "postID"), request.Direction, session.User)
	if err != nil {
		writePostError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, post)
}

func writePostError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "post or community not found")
	case errors.Is(err, service.ErrCommunityPermission), errors.Is(err, service.ErrPostLocked):
		writeError(w, http.StatusForbidden, err.Error())
	default:
		writeError(w, http.StatusBadRequest, err.Error())
	}
}
