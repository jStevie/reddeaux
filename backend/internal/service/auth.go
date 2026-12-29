package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAuthDisabled       = errors.New("authentication method is disabled")
	ErrRegistrationOff    = errors.New("public registration is disabled")
)

type AuthService struct {
	users    repository.UserRepository
	settings *SettingsService
	sessions *SessionService
}

func NewAuth(users repository.UserRepository, settings *SettingsService, sessions *SessionService) *AuthService {
	return &AuthService{users: users, settings: settings, sessions: sessions}
}

func (s *AuthService) Login(ctx context.Context, request models.LoginRequest) (string, models.Session, error) {
	enabled, err := s.settings.Bool(ctx, "auth.local.enabled")
	if err != nil {
		return "", models.Session{}, err
	}
	if !enabled {
		return "", models.Session{}, ErrAuthDisabled
	}
	stored, err := s.users.FindByEmail(ctx, request.Email)
	if errors.Is(err, repository.ErrNotFound) || stored.PasswordHash == "" {
		return "", models.Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return "", models.Session{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte(request.Password)); err != nil {
		return "", models.Session{}, ErrInvalidCredentials
	}
	return s.sessions.Create(ctx, stored.User)
}

func (s *AuthService) Register(ctx context.Context, request models.RegisterRequest) (string, models.Session, error) {
	enabled, err := s.settings.Bool(ctx, "auth.public_registration")
	if err != nil {
		return "", models.Session{}, err
	}
	if !enabled {
		return "", models.Session{}, ErrRegistrationOff
	}
	request.Email = strings.TrimSpace(strings.ToLower(request.Email))
	request.Username = strings.TrimSpace(strings.ToLower(request.Username))
	request.DisplayName = strings.TrimSpace(request.DisplayName)
	if _, err := mail.ParseAddress(request.Email); err != nil {
		return "", models.Session{}, errors.New("invalid email address")
	}
	if err := repository.ValidateUsername(request.Username); err != nil {
		return "", models.Session{}, err
	}
	if len(request.DisplayName) == 0 || len(request.DisplayName) > 80 {
		return "", models.Session{}, errors.New("display name must be between 1 and 80 characters")
	}
	if len(request.Password) < 12 || len(request.Password) > 128 {
		return "", models.Session{}, errors.New("password must be between 12 and 128 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", models.Session{}, fmt.Errorf("hash password: %w", err)
	}
	userID, err := NewID()
	if err != nil {
		return "", models.Session{}, err
	}
	user, err := s.users.Create(ctx, repository.StoredUser{
		User: models.User{
			ID:          userID,
			Email:       request.Email,
			Username:    request.Username,
			DisplayName: request.DisplayName,
		},
		PasswordHash: string(hash),
	})
	if err != nil {
		return "", models.Session{}, err
	}
	return s.sessions.Create(ctx, user)
}

func (s *AuthService) FindOrCreateExternal(ctx context.Context, provider string, subject, email, displayName string) (models.User, error) {
	identity := repository.ExternalIdentity{
		Provider: provider,
		Subject:  subject,
		Email:    strings.TrimSpace(strings.ToLower(email)),
	}
	if len(displayName) > 80 {
		displayName = displayName[:80]
	}
	user, err := s.users.FindExternal(ctx, identity)
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return models.User{}, err
	}
	stored, err := s.users.FindByEmail(ctx, identity.Email)
	if err == nil {
		if err := s.users.LinkExternal(ctx, stored.ID, identity); err != nil {
			return models.User{}, err
		}
		return stored.User, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return models.User{}, err
	}
	username := externalUsername(identity.Email)
	for attempt := 0; attempt < 5; attempt++ {
		candidate := username
		if attempt > 0 {
			suffix, tokenErr := randomToken(4)
			if tokenErr != nil {
				return models.User{}, tokenErr
			}
			candidate += "_" + strings.NewReplacer("-", "x", "_", "x").Replace(suffix[:4])
		}
		if displayName == "" {
			displayName = candidate
		}
		userID, err := NewID()
		if err != nil {
			return models.User{}, err
		}
		user, createErr := s.users.Create(ctx, repository.StoredUser{User: models.User{
			ID:          userID,
			Email:       identity.Email,
			Username:    candidate,
			DisplayName: displayName,
		}})
		if errors.Is(createErr, repository.ErrUserExists) {
			existing, findErr := s.users.FindByEmail(ctx, identity.Email)
			if findErr == nil {
				if err := s.users.LinkExternal(ctx, existing.ID, identity); err != nil {
					return models.User{}, err
				}
				return existing.User, nil
			}
			continue
		}
		if createErr != nil {
			return models.User{}, createErr
		}
		if err := s.users.LinkExternal(ctx, user.ID, identity); err != nil {
			return models.User{}, err
		}
		return user, nil
	}
	return models.User{}, errors.New("unable to allocate a unique username")
}

func (s *AuthService) CreateSession(ctx context.Context, user models.User) (string, models.Session, error) {
	return s.sessions.Create(ctx, user)
}

func (s *AuthService) Methods(ctx context.Context) (models.AuthMethodsResponse, error) {
	local, err := s.settings.Bool(ctx, "auth.local.enabled")
	if err != nil {
		return models.AuthMethodsResponse{}, err
	}
	registration, err := s.settings.Bool(ctx, "auth.public_registration")
	if err != nil {
		return models.AuthMethodsResponse{}, err
	}
	oidcEnabled, err := s.settings.Bool(ctx, "auth.oidc.enabled")
	if err != nil {
		return models.AuthMethodsResponse{}, err
	}
	github, err := s.settings.Bool(ctx, "auth.github.enabled")
	if err != nil {
		return models.AuthMethodsResponse{}, err
	}
	ecosystem, err := s.settings.Bool(ctx, "auth.ecosystem.enabled")
	if err != nil {
		return models.AuthMethodsResponse{}, err
	}
	oidcProvider, err := s.settings.String(ctx, "auth.oidc.provider")
	if err != nil {
		return models.AuthMethodsResponse{}, err
	}
	return models.AuthMethodsResponse{
		Local:        local,
		Registration: registration,
		OIDC:         oidcEnabled,
		OIDCProvider: oidcProvider,
		GitHub:       github,
		Ecosystem:    ecosystem,
	}, nil
}

func NewID() (string, error) {
	token, err := randomToken(18)
	if err != nil {
		return "", err
	}
	return token, nil
}

func externalUsername(email string) string {
	prefix := strings.Split(email, "@")[0]
	var builder strings.Builder
	for _, char := range strings.ToLower(prefix) {
		if len(builder.String()) >= 18 {
			break
		}
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '_' {
			builder.WriteRune(char)
		}
	}
	if builder.Len() < 3 {
		builder.WriteString("member")
	}
	return builder.String()
}
