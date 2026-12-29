package handler

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
	"github.com/reddeaux/reddeaux/internal/service"
)

type CommunityHandler struct {
	communities *service.CommunityService
	storage     *service.StorageService
	users       repository.UserRepository
}

func NewCommunity(communities *service.CommunityService, storage *service.StorageService, users repository.UserRepository) *CommunityHandler {
	return &CommunityHandler{communities: communities, storage: storage, users: users}
}

func (h *CommunityHandler) Routing(w http.ResponseWriter, r *http.Request) {
	config, err := h.communities.Routing(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "routing configuration unavailable")
		return
	}
	writeJSON(w, http.StatusOK, config)
}

func (h *CommunityHandler) List(w http.ResponseWriter, r *http.Request) {
	community, err := h.communities.List(r.Context(), viewerID(r))
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unable to list communities")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"communities": community})
}

func (h *CommunityHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := SessionFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var request models.CreateCommunityRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	community, err := h.communities.Create(r.Context(), user.User, request)
	switch {
	case errors.Is(err, repository.ErrCommunityExists):
		writeError(w, http.StatusConflict, "community slug is already in use")
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeJSON(w, http.StatusCreated, community)
	}
}

func (h *CommunityHandler) Get(w http.ResponseWriter, r *http.Request) {
	community, err := h.communities.Get(r.Context(), chi.URLParam(r, "slug"), optionalUser(r))
	writeCommunity(w, community, err)
}

func (h *CommunityHandler) Dynamic(w http.ResponseWriter, r *http.Request) {
	config, err := h.communities.Routing(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "routing configuration unavailable")
		return
	}
	prefix := chi.URLParam(r, "prefix")
	slug := chi.URLParam(r, "slug")
	switch prefix {
	case config.CommunityPrefix:
		community, err := h.communities.Get(r.Context(), slug, optionalUser(r))
		writeCommunity(w, community, err)
	case config.UserPrefix:
		user, err := h.users.FindByUsername(r.Context(), strings.TrimPrefix(slug, "@"))
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "unable to load user")
			return
		}
		writeJSON(w, http.StatusOK, publicUser(user.User))
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}

func (h *CommunityHandler) UserAt(w http.ResponseWriter, r *http.Request) {
	config, err := h.communities.Routing(r.Context())
	if err != nil || config.UserPrefix != "@" {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	user, err := h.users.FindByUsername(r.Context(), chi.URLParam(r, "username"))
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unable to load user")
		return
	}
	writeJSON(w, http.StatusOK, publicUser(user.User))
}

func (h *CommunityHandler) Join(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	community, err := h.communities.Join(r.Context(), chi.URLParam(r, "slug"), session.User)
	writeCommunity(w, community, err)
}

func (h *CommunityHandler) Leave(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	community, err := h.communities.Leave(r.Context(), chi.URLParam(r, "slug"), session.User)
	writeCommunity(w, community, err)
}

func (h *CommunityHandler) Rules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.communities.Rules(r.Context(), chi.URLParam(r, "slug"), optionalUser(r))
	if err != nil {
		writeCommunityError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": rules})
}

func (h *CommunityHandler) ReplaceRules(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	var request struct {
		Rules []models.RuleRequest `json:"rules"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.communities.ReplaceRules(r.Context(), chi.URLParam(r, "slug"), session.User, request.Rules); err != nil {
		writeCommunityError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CommunityHandler) Flairs(w http.ResponseWriter, r *http.Request) {
	flairs, err := h.communities.Flairs(r.Context(), chi.URLParam(r, "slug"), optionalUser(r))
	if err != nil {
		writeCommunityError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"flairs": flairs})
}

func (h *CommunityHandler) CreateFlair(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	var request models.CreateFlairRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	flair, err := h.communities.CreateFlair(r.Context(), chi.URLParam(r, "slug"), session.User, request)
	if errors.Is(err, repository.ErrFlairExists) {
		writeError(w, http.StatusConflict, "a flair with this label already exists")
		return
	}
	if err != nil {
		writeCommunityError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, flair)
}

func (h *CommunityHandler) AssignUserFlair(w http.ResponseWriter, r *http.Request) {
	session, _ := SessionFromContext(r.Context())
	var request struct {
		FlairID string `json:"flairId"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.communities.AssignUserFlair(r.Context(), chi.URLParam(r, "slug"), request.FlairID, session.User); err != nil {
		writeCommunityError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CommunityHandler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart upload")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()
	object, err := h.storage.Upload(r.Context(), file, header.Size, header.Header.Get("Content-Type"))
	switch {
	case errors.Is(err, service.ErrUploadTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, err.Error())
	case errors.Is(err, service.ErrMIMEType):
		writeError(w, http.StatusUnsupportedMediaType, err.Error())
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeJSON(w, http.StatusCreated, object)
	}
}

func (h *CommunityHandler) Media(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "*")
	reader, contentType, err := h.storage.Open(r.Context(), key)
	if err != nil {
		writeError(w, http.StatusNotFound, "media not found")
		return
	}
	defer reader.Close()
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.Copy(w, reader)
}

func writeCommunity(w http.ResponseWriter, community models.Community, err error) {
	if err != nil {
		writeCommunityError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, community)
}

func writeCommunityError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "community not found")
	case errors.Is(err, service.ErrCommunityPermission):
		writeError(w, http.StatusForbidden, err.Error())
	default:
		writeError(w, http.StatusBadRequest, err.Error())
	}
}

func viewerID(r *http.Request) string {
	session, _ := SessionFromContext(r.Context())
	return session.User.ID
}

func optionalUser(r *http.Request) models.User {
	session, _ := SessionFromContext(r.Context())
	return session.User
}

func publicUser(user models.User) map[string]any {
	return map[string]any{
		"id": user.ID, "username": user.Username, "displayName": user.DisplayName,
		"createdAt": user.CreatedAt, "roles": user.Roles,
	}
}
