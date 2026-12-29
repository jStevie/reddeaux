package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/repository"
)

var ErrSessionNotFound = fmt.Errorf("session not found")

type SessionService struct {
	cache cache.Provider
	users repository.UserRepository
	ttl   time.Duration
}

func NewSessions(cacheProvider cache.Provider, users repository.UserRepository) *SessionService {
	return &SessionService{cache: cacheProvider, users: users, ttl: 24 * time.Hour}
}

func (s *SessionService) Create(ctx context.Context, user models.User) (string, models.Session, error) {
	token, err := randomToken(32)
	if err != nil {
		return "", models.Session{}, err
	}
	session := models.Session{
		ID:        token,
		UserID:    user.ID,
		User:      user,
		ExpiresAt: time.Now().UTC().Add(s.ttl),
	}
	data, err := json.Marshal(session)
	if err != nil {
		return "", models.Session{}, fmt.Errorf("encode session: %w", err)
	}
	if err := s.cache.Set(ctx, sessionKey(token), string(data), s.ttl); err != nil {
		return "", models.Session{}, err
	}
	return token, session, nil
}

func (s *SessionService) Get(ctx context.Context, token string) (models.Session, error) {
	raw, found, err := s.cache.Get(ctx, sessionKey(token))
	if err != nil {
		return models.Session{}, err
	}
	if !found {
		return models.Session{}, ErrSessionNotFound
	}
	var session models.Session
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return models.Session{}, fmt.Errorf("decode session: %w", err)
	}
	if time.Now().After(session.ExpiresAt) {
		_ = s.cache.Delete(ctx, sessionKey(token))
		return models.Session{}, ErrSessionNotFound
	}
	user, err := s.users.FindByID(ctx, session.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		_ = s.cache.Delete(ctx, sessionKey(token))
		return models.Session{}, ErrSessionNotFound
	}
	if err != nil {
		return models.Session{}, err
	}
	session.User = user
	return session, nil
}

func (s *SessionService) Revoke(ctx context.Context, token string) error {
	return s.cache.Delete(ctx, sessionKey(token))
}

type OAuthState struct {
	Kind     string `json:"kind"`
	Nonce    string `json:"nonce"`
	Verifier string `json:"verifier"`
}

func (s *SessionService) NewState(ctx context.Context, kind string) (string, OAuthState, error) {
	token, err := randomToken(24)
	if err != nil {
		return "", OAuthState{}, err
	}
	nonce, err := randomToken(24)
	if err != nil {
		return "", OAuthState{}, err
	}
	verifier, err := randomToken(32)
	if err != nil {
		return "", OAuthState{}, err
	}
	state := OAuthState{Kind: kind, Nonce: nonce, Verifier: verifier}
	data, err := json.Marshal(state)
	if err != nil {
		return "", OAuthState{}, err
	}
	if err := s.cache.Set(ctx, oauthStateKey(token), string(data), 10*time.Minute); err != nil {
		return "", OAuthState{}, err
	}
	return token, state, nil
}

func (s *SessionService) ConsumeState(ctx context.Context, state, kind string) (OAuthState, error) {
	stored, found, err := s.cache.Get(ctx, oauthStateKey(state))
	if err != nil {
		return OAuthState{}, err
	}
	var oauthState OAuthState
	if !found || json.Unmarshal([]byte(stored), &oauthState) != nil || oauthState.Kind != kind {
		return OAuthState{}, fmt.Errorf("invalid OAuth state")
	}
	if err := s.cache.Delete(ctx, oauthStateKey(state)); err != nil {
		return OAuthState{}, err
	}
	return oauthState, nil
}

func randomToken(size int) (string, error) {
	raw := make([]byte, size)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func sessionKey(token string) string    { return "session:" + token }
func oauthStateKey(token string) string { return "oauth-state:" + token }
