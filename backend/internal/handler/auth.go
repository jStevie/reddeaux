package handler

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
	"github.com/reddeaux/reddeaux/internal/service"
)

const sessionCookieName = "reddeaux_session"
const oauthStateCookieName = "reddeaux_oauth_state"

type AuthHandler struct {
	auth        *service.AuthService
	external    *service.ExternalAuthService
	sessions    *service.SessionService
	settings    *service.SettingsService
	frontendURL string
	secure      bool
}

func NewAuth(auth *service.AuthService, external *service.ExternalAuthService, sessions *service.SessionService, settings *service.SettingsService, frontendURL, environment string) *AuthHandler {
	return &AuthHandler{
		auth:        auth,
		external:    external,
		sessions:    sessions,
		settings:    settings,
		frontendURL: strings.TrimRight(frontendURL, "/"),
		secure:      environment == "production",
	}
}

func (h *AuthHandler) Methods(w http.ResponseWriter, r *http.Request) {
	methods, err := h.auth.Methods(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "authentication configuration unavailable")
		return
	}
	writeJSON(w, http.StatusOK, methods)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request models.LoginRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	token, session, err := h.auth.Login(r.Context(), request)
	if errors.Is(err, service.ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.setCookie(w, r, token, session.ExpiresAt)
	writeJSON(w, http.StatusOK, models.AuthResponse{User: session.User})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var request models.RegisterRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	token, session, err := h.auth.Register(r.Context(), request)
	if errors.Is(err, repository.ErrUserExists) {
		writeError(w, http.StatusConflict, "email or username is already in use")
		return
	}
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.setCookie(w, r, token, session.ExpiresAt)
	writeJSON(w, http.StatusCreated, models.AuthResponse{User: session.User})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	session, ok := SessionFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	writeJSON(w, http.StatusOK, models.AuthResponse{User: session.User})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil {
		_ = h.sessions.Revoke(r.Context(), cookie.Value)
	}
	h.clearCookie(w, r)
	writeJSON(w, http.StatusNoContent, nil)
}

func (h *AuthHandler) BeginOIDC(w http.ResponseWriter, r *http.Request) {
	target, state, err := h.external.BeginOIDC(r.Context())
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.setOAuthStateCookie(w, r, state)
	http.Redirect(w, r, target, http.StatusFound)
}

func (h *AuthHandler) CompleteOIDC(w http.ResponseWriter, r *http.Request) {
	if !h.validOAuthStateCookie(w, r) {
		http.Redirect(w, r, h.frontendURL+"/login?error=state", http.StatusFound)
		return
	}
	h.completeExternal(w, r, func() (models.User, error) {
		return h.external.CompleteOIDC(r.Context(), r.URL.Query().Get("code"), r.URL.Query().Get("state"))
	})
}

func (h *AuthHandler) BeginGitHub(w http.ResponseWriter, r *http.Request) {
	target, state, err := h.external.BeginGitHub(r.Context())
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.setOAuthStateCookie(w, r, state)
	http.Redirect(w, r, target, http.StatusFound)
}

func (h *AuthHandler) CompleteGitHub(w http.ResponseWriter, r *http.Request) {
	if !h.validOAuthStateCookie(w, r) {
		http.Redirect(w, r, h.frontendURL+"/login?error=state", http.StatusFound)
		return
	}
	h.completeExternal(w, r, func() (models.User, error) {
		return h.external.CompleteGitHub(r.Context(), r.URL.Query().Get("code"), r.URL.Query().Get("state"))
	})
}

func (h *AuthHandler) Ecosystem(w http.ResponseWriter, r *http.Request) {
	var request models.EcosystemLoginRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	headerToken := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if request.Token == "" {
		request.Token = headerToken
	}
	if request.Token == "" {
		writeError(w, http.StatusBadRequest, "token is required")
		return
	}
	user, err := h.external.Ecosystem(r.Context(), request.Token)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.createExternalSession(w, r, user)
}

func (h *AuthHandler) completeExternal(w http.ResponseWriter, r *http.Request, complete func() (models.User, error)) {
	if r.URL.Query().Get("error") != "" {
		http.Redirect(w, r, h.frontendURL+"/login?error=provider", http.StatusFound)
		return
	}
	user, err := complete()
	if err != nil {
		http.Redirect(w, r, h.frontendURL+"/login?error=authentication", http.StatusFound)
		return
	}
	token, session, err := h.auth.CreateSession(r.Context(), user)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "session creation failed")
		return
	}
	h.setCookie(w, r, token, session.ExpiresAt)
	http.Redirect(w, r, h.frontendURL, http.StatusFound)
}

func (h *AuthHandler) createExternalSession(w http.ResponseWriter, r *http.Request, user models.User) {
	token, session, err := h.auth.CreateSession(r.Context(), user)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "session creation failed")
		return
	}
	h.setCookie(w, r, token, session.ExpiresAt)
	writeJSON(w, http.StatusOK, models.AuthResponse{User: session.User})
}

func (h *AuthHandler) setCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	domain, err := h.settings.String(r.Context(), "auth.cookie.domain")
	if err != nil {
		domain = ""
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Domain:   domain,
		Expires:  expires,
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) clearCookie(w http.ResponseWriter, r *http.Request) {
	domain, _ := h.settings.String(r.Context(), "auth.cookie.domain")
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Domain:   domain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) setOAuthStateCookie(w http.ResponseWriter, r *http.Request, state string) {
	domain, _ := h.settings.String(r.Context(), "auth.cookie.domain")
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    state,
		Path:     "/",
		Domain:   domain,
		MaxAge:   600,
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) validOAuthStateCookie(w http.ResponseWriter, r *http.Request) bool {
	cookie, err := r.Cookie(oauthStateCookieName)
	domain, _ := h.settings.String(r.Context(), "auth.cookie.domain")
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    "",
		Path:     "/",
		Domain:   domain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
	})
	state := r.URL.Query().Get("state")
	return err == nil && len(cookie.Value) == len(state) &&
		subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(state)) == 1
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid JSON request: %w", err)
	}
	return nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": message})
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrAuthDisabled), errors.Is(err, service.ErrRegistrationOff):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, repository.ErrUserExists):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusBadRequest, err.Error())
	}
}
