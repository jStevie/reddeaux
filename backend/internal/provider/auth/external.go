package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

type Claims struct {
	Subject       string
	Email         string
	EmailVerified bool
	DisplayName   string
}

type OIDCProvider struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

func (p OIDCProvider) Begin(ctx context.Context, state, nonce, verifier string) (string, error) {
	config, _, err := p.config(ctx)
	if err != nil {
		return "", err
	}
	return config.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.S256ChallengeOption(verifier),
	), nil
}

func (p OIDCProvider) Complete(ctx context.Context, code, verifier, nonce string) (Claims, error) {
	config, provider, err := p.config(ctx)
	if err != nil {
		return Claims{}, err
	}
	token, err := config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Claims{}, fmt.Errorf("exchange OIDC code: %w", err)
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return Claims{}, errors.New("OIDC token response did not contain an id_token")
	}
	verified, err := provider.Verifier(&oidc.Config{ClientID: p.ClientID}).Verify(ctx, rawIDToken)
	if err != nil {
		return Claims{}, fmt.Errorf("verify OIDC token: %w", err)
	}
	var claims struct {
		Email      string `json:"email"`
		Name       string `json:"name"`
		EmailValid bool   `json:"email_verified"`
		Nonce      string `json:"nonce"`
	}
	if err := verified.Claims(&claims); err != nil {
		return Claims{}, fmt.Errorf("decode OIDC claims: %w", err)
	}
	if claims.Email == "" || (claims.EmailValid == false) {
		return Claims{}, errors.New("OIDC identity must provide a verified email")
	}
	if claims.Nonce != nonce {
		return Claims{}, errors.New("OIDC nonce mismatch")
	}
	return Claims{Subject: verified.Subject, Email: claims.Email, EmailVerified: claims.EmailValid, DisplayName: claims.Name}, nil
}

func (p OIDCProvider) config(ctx context.Context) (*oauth2.Config, *oidc.Provider, error) {
	if strings.TrimSpace(p.Issuer) == "" || strings.TrimSpace(p.ClientID) == "" || strings.TrimSpace(p.RedirectURL) == "" {
		return nil, nil, errors.New("OIDC issuer, client ID, and redirect URL are required")
	}
	provider, err := oidc.NewProvider(ctx, p.Issuer)
	if err != nil {
		return nil, nil, fmt.Errorf("discover OIDC provider: %w", err)
	}
	return &oauth2.Config{
		ClientID:     p.ClientID,
		ClientSecret: p.ClientSecret,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  p.RedirectURL,
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}, provider, nil
}

type GitHubProvider struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	HTTPClient   *http.Client
}

func (p GitHubProvider) Begin(state, verifier string) (string, error) {
	config, err := p.config()
	if err != nil {
		return "", err
	}
	return config.AuthCodeURL(state, oauth2.AccessTypeOnline, oauth2.S256ChallengeOption(verifier)), nil
}

func (p GitHubProvider) Complete(ctx context.Context, code, verifier string) (Claims, error) {
	config, err := p.config()
	if err != nil {
		return Claims{}, err
	}
	token, err := config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Claims{}, fmt.Errorf("exchange GitHub code: %w", err)
	}
	client := p.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return Claims{}, err
	}
	request.Header.Set("Authorization", "Bearer "+token.AccessToken)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	response, err := client.Do(request)
	if err != nil {
		return Claims{}, fmt.Errorf("fetch GitHub user: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, response.Body)
		return Claims{}, fmt.Errorf("GitHub user API returned %d", response.StatusCode)
	}
	var profile struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&profile); err != nil {
		return Claims{}, fmt.Errorf("decode GitHub user: %w", err)
	}
	if profile.Email == "" {
		profile.Email, err = fetchGitHubEmail(ctx, client, token.AccessToken)
		if err != nil {
			return Claims{}, err
		}
	}
	return Claims{
		Subject:       fmt.Sprintf("%d", profile.ID),
		Email:         profile.Email,
		EmailVerified: true,
		DisplayName:   firstNonEmpty(profile.Name, profile.Login),
	}, nil
}

func (p GitHubProvider) config() (*oauth2.Config, error) {
	if strings.TrimSpace(p.ClientID) == "" || strings.TrimSpace(p.RedirectURL) == "" {
		return nil, errors.New("GitHub client ID and redirect URL are required")
	}
	return &oauth2.Config{
		ClientID:     p.ClientID,
		ClientSecret: p.ClientSecret,
		Endpoint:     github.Endpoint,
		RedirectURL:  p.RedirectURL,
		Scopes:       []string{"read:user", "user:email"},
	}, nil
}

func fetchGitHubEmail(ctx context.Context, client *http.Client, token string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("fetch GitHub emails: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub email API returned %d", response.StatusCode)
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&emails); err != nil {
		return "", err
	}
	for _, email := range emails {
		if email.Primary && email.Verified {
			return email.Email, nil
		}
	}
	return "", errors.New("GitHub identity did not provide a verified primary email")
}

type EcosystemProvider struct {
	Issuer           string
	Audience         string
	JWKSURL          string
	IntrospectionURL string
	IntrospectionKey string
	HTTPClient       *http.Client
}

func (p EcosystemProvider) Verify(ctx context.Context, token string) (Claims, error) {
	if p.IntrospectionURL != "" {
		return p.introspect(ctx, token)
	}
	if p.Issuer == "" || p.Audience == "" || p.JWKSURL == "" {
		return Claims{}, errors.New("ecosystem issuer, audience, and JWKS URL are required")
	}
	verifier := oidc.NewVerifier(p.Issuer, oidc.NewRemoteKeySet(ctx, p.JWKSURL), &oidc.Config{ClientID: p.Audience})
	verified, err := verifier.Verify(ctx, token)
	if err != nil {
		return Claims{}, fmt.Errorf("verify ecosystem token: %w", err)
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := verified.Claims(&claims); err != nil {
		return Claims{}, fmt.Errorf("decode ecosystem claims: %w", err)
	}
	return Claims{Subject: verified.Subject, Email: claims.Email, EmailVerified: claims.EmailVerified, DisplayName: claims.Name}, nil
}

func (p EcosystemProvider) introspect(ctx context.Context, token string) (Claims, error) {
	values := url.Values{"token": []string{token}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.IntrospectionURL, strings.NewReader(values.Encode()))
	if err != nil {
		return Claims{}, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if p.IntrospectionKey != "" {
		request.Header.Set("Authorization", "Bearer "+p.IntrospectionKey)
	}
	client := p.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	response, err := client.Do(request)
	if err != nil {
		return Claims{}, fmt.Errorf("introspect ecosystem token: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Claims{}, fmt.Errorf("ecosystem introspection returned %d", response.StatusCode)
	}
	var result struct {
		Active        bool   `json:"active"`
		Subject       string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result); err != nil {
		return Claims{}, fmt.Errorf("decode ecosystem introspection: %w", err)
	}
	if !result.Active {
		return Claims{}, errors.New("ecosystem token is inactive")
	}
	return Claims{Subject: result.Subject, Email: result.Email, EmailVerified: result.EmailVerified, DisplayName: result.Name}, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
