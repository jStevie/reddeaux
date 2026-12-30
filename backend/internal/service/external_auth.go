package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/reddeaux/reddeaux/internal/models"
	authprovider "github.com/reddeaux/reddeaux/internal/provider/auth"
)

type ExternalAuthService struct {
	auth     *AuthService
	settings *SettingsService
	sessions *SessionService
}

func NewExternalAuth(auth *AuthService, settings *SettingsService, sessions *SessionService) *ExternalAuthService {
	return &ExternalAuthService{auth: auth, settings: settings, sessions: sessions}
}

func (s *ExternalAuthService) BeginOIDC(ctx context.Context) (string, string, error) {
	enabled, err := s.settings.Bool(ctx, "auth.oidc.enabled")
	if err != nil {
		return "", "", err
	}
	if !enabled {
		return "", "", ErrAuthDisabled
	}
	state, pending, err := s.sessions.NewState(ctx, "oidc")
	if err != nil {
		return "", "", err
	}
	provider, err := s.oidcProvider(ctx)
	if err != nil {
		return "", "", err
	}
	target, err := provider.Begin(ctx, state, pending.Nonce, pending.Verifier)
	return target, state, err
}

func (s *ExternalAuthService) CompleteOIDC(ctx context.Context, code, state string) (models.User, error) {
	pending, err := s.sessions.ConsumeState(ctx, state, "oidc")
	if err != nil {
		return models.User{}, err
	}
	provider, err := s.oidcProvider(ctx)
	if err != nil {
		return models.User{}, err
	}
	claims, err := provider.Complete(ctx, code, pending.Verifier, pending.Nonce)
	if err != nil {
		return models.User{}, err
	}
	return s.complete(ctx, "oidc", claims)
}

func (s *ExternalAuthService) BeginGitHub(ctx context.Context) (string, string, error) {
	enabled, err := s.settings.Bool(ctx, "auth.github.enabled")
	if err != nil {
		return "", "", err
	}
	if !enabled {
		return "", "", ErrAuthDisabled
	}
	state, pending, err := s.sessions.NewState(ctx, "github")
	if err != nil {
		return "", "", err
	}
	provider, err := s.githubProvider(ctx)
	if err != nil {
		return "", "", err
	}
	target, err := provider.Begin(state, pending.Verifier)
	return target, state, err
}

func (s *ExternalAuthService) CompleteGitHub(ctx context.Context, code, state string) (models.User, error) {
	pending, err := s.sessions.ConsumeState(ctx, state, "github")
	if err != nil {
		return models.User{}, err
	}
	provider, err := s.githubProvider(ctx)
	if err != nil {
		return models.User{}, err
	}
	claims, err := provider.Complete(ctx, code, pending.Verifier)
	if err != nil {
		return models.User{}, err
	}
	return s.complete(ctx, "github", claims)
}

func (s *ExternalAuthService) Ecosystem(ctx context.Context, token string) (models.User, error) {
	enabled, err := s.settings.Bool(ctx, "auth.ecosystem.enabled")
	if err != nil {
		return models.User{}, err
	}
	if !enabled {
		return models.User{}, ErrAuthDisabled
	}
	issuer, _ := s.settings.String(ctx, "auth.ecosystem.issuer")
	audience, _ := s.settings.String(ctx, "auth.ecosystem.audience")
	jwksURL, _ := s.settings.String(ctx, "auth.ecosystem.jwks_url")
	introspectionURL, _ := s.settings.String(ctx, "auth.ecosystem.introspection_url")
	introspectionToken, _ := s.settings.String(ctx, "auth.ecosystem.introspection_token")
	provider := authprovider.EcosystemProvider{
		Issuer:           issuer,
		Audience:         audience,
		JWKSURL:          jwksURL,
		IntrospectionURL: introspectionURL,
		IntrospectionKey: introspectionToken,
	}
	claims, err := provider.Verify(ctx, token)
	if err != nil {
		return models.User{}, err
	}
	return s.complete(ctx, "ecosystem", claims)
}

func (s *ExternalAuthService) oidcProvider(ctx context.Context) (authprovider.OIDCProvider, error) {
	issuer, err := s.settings.String(ctx, "auth.oidc.issuer")
	if err != nil {
		return authprovider.OIDCProvider{}, err
	}
	clientID, err := s.settings.String(ctx, "auth.oidc.client_id")
	if err != nil {
		return authprovider.OIDCProvider{}, err
	}
	clientSecret, err := s.settings.String(ctx, "auth.oidc.client_secret")
	if err != nil {
		return authprovider.OIDCProvider{}, err
	}
	redirectURL, err := s.settings.String(ctx, "auth.oidc.redirect_url")
	if err != nil {
		return authprovider.OIDCProvider{}, err
	}
	return authprovider.OIDCProvider{
		Issuer: issuer, ClientID: clientID, ClientSecret: clientSecret, RedirectURL: redirectURL,
	}, nil
}

func (s *ExternalAuthService) githubProvider(ctx context.Context) (authprovider.GitHubProvider, error) {
	clientID, err := s.settings.String(ctx, "auth.github.client_id")
	if err != nil {
		return authprovider.GitHubProvider{}, err
	}
	clientSecret, err := s.settings.String(ctx, "auth.github.client_secret")
	if err != nil {
		return authprovider.GitHubProvider{}, err
	}
	redirectURL, err := s.settings.String(ctx, "auth.github.redirect_url")
	if err != nil {
		return authprovider.GitHubProvider{}, err
	}
	return authprovider.GitHubProvider{
		ClientID: clientID, ClientSecret: clientSecret, RedirectURL: redirectURL,
	}, nil
}

func (s *ExternalAuthService) complete(ctx context.Context, provider string, claims authprovider.Claims) (models.User, error) {
	claims.Email = strings.TrimSpace(strings.ToLower(claims.Email))
	claims.Subject = strings.TrimSpace(claims.Subject)
	if claims.Subject == "" {
		return models.User{}, errors.New("external identity is missing a subject")
	}
	if !claims.EmailVerified {
		return models.User{}, errors.New("external identity must provide a verified email")
	}
	if _, err := mail.ParseAddress(claims.Email); err != nil {
		return models.User{}, fmt.Errorf("external identity email is invalid: %w", err)
	}
	return s.auth.FindOrCreateExternal(ctx, provider, claims.Subject, claims.Email, strings.TrimSpace(claims.DisplayName))
}
