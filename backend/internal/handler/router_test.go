package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/reddeaux/reddeaux/internal/config"
	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/provider/database"
	"github.com/reddeaux/reddeaux/internal/provider/linkpreview"
	"github.com/reddeaux/reddeaux/internal/provider/secret"
	"github.com/reddeaux/reddeaux/internal/repository"
	"github.com/reddeaux/reddeaux/internal/service"
	"github.com/reddeaux/reddeaux/migrations"
)

func TestOperationalEndpoints(t *testing.T) {
	router, _, _, _, cleanup := testRouter(t)
	defer cleanup()

	for _, path := range []string{"/healthz", "/readyz", "/api/v1/system/status"} {
		request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", path, response.Code, response.Body.String())
		}
	}

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/readyz", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	var readiness models.ReadinessResponse
	if err := json.NewDecoder(response.Body).Decode(&readiness); err != nil {
		t.Fatal(err)
	}
	if readiness.Database.Status != "ok" || readiness.Cache.Status != "ok" {
		t.Fatalf("readiness = %+v", readiness)
	}
}

func TestPlatformAdminRBACAndCSRF(t *testing.T) {
	router, users, sessions, _, cleanup := testRouter(t)
	defer cleanup()
	ctx := context.Background()

	standardUser, err := users.Create(ctx, repository.StoredUser{User: models.User{
		ID: "user-id", Email: "user@example.com", Username: "standard_user", DisplayName: "Standard",
	}})
	if err != nil {
		t.Fatal(err)
	}
	administrator, err := users.Create(ctx, repository.StoredUser{User: models.User{
		ID: "admin-id", Email: "admin@example.com", Username: "platform_admin", DisplayName: "Admin",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := users.AssignRole(ctx, administrator.ID, "platform_admin"); err != nil {
		t.Fatal(err)
	}
	administrator.Roles, err = users.Roles(ctx, administrator.ID)
	if err != nil {
		t.Fatal(err)
	}
	userToken, _, err := sessions.Create(ctx, standardUser)
	if err != nil {
		t.Fatal(err)
	}
	adminToken, _, err := sessions.Create(ctx, administrator)
	if err != nil {
		t.Fatal(err)
	}

	assertStatus(t, router, http.MethodGet, "/api/v1/admin/settings/", userToken, "", "", http.StatusForbidden)
	assertStatus(t, router, http.MethodGet, "/api/v1/admin/settings/", adminToken, "", "", http.StatusOK)
	assertStatus(t, router, http.MethodPatch, "/api/v1/admin/settings/", adminToken, "", `{"settings":[{"key":"branding.name","value":"Changed"}]}`, http.StatusForbidden)
	assertStatus(t, router, http.MethodPatch, "/api/v1/admin/settings/", adminToken, "http://localhost:3000", `{"settings":[{"key":"branding.name","value":"Changed"}]}`, http.StatusNoContent)
	if err := users.RemoveRole(ctx, administrator.ID, "platform_admin"); err != nil {
		t.Fatal(err)
	}
	assertStatus(t, router, http.MethodGet, "/api/v1/admin/settings/", adminToken, "", "", http.StatusForbidden)
}

func TestOAuthStateMustMatchBrowserCookie(t *testing.T) {
	_, _, _, settings, cleanup := testRouter(t)
	defer cleanup()
	handler := NewAuth(nil, nil, nil, settings, "http://localhost:3000", "test")

	request := httptest.NewRequest(http.MethodGet, "/callback?state=expected", nil)
	request.AddCookie(&http.Cookie{Name: oauthStateCookieName, Value: "expected"})
	response := httptest.NewRecorder()
	if !handler.validOAuthStateCookie(response, request) {
		t.Fatal("matching OAuth state cookie was rejected")
	}
	mismatch := httptest.NewRequest(http.MethodGet, "/callback?state=attacker", nil)
	mismatch.AddCookie(&http.Cookie{Name: oauthStateCookieName, Value: "victim"})
	if handler.validOAuthStateCookie(httptest.NewRecorder(), mismatch) {
		t.Fatal("mismatched OAuth state cookie was accepted")
	}
}

func testRouter(t *testing.T) (http.Handler, repository.UserRepository, *service.SessionService, *service.SettingsService, func()) {
	t.Helper()
	db, err := database.Open(config.Database{
		Driver: "sqlite", URL: ":memory:", MaxOpenConns: 1, MaxIdleConns: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	cacheProvider, err := cache.Open(config.Cache{Driver: "memory"})
	if err != nil {
		t.Fatal(err)
	}
	if err := migrations.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.New("")
	if err != nil {
		t.Fatal(err)
	}
	settings := service.NewSettings(repository.NewSettings(db), cacheProvider, cipher)
	users := repository.NewUsers(db)
	sessions := service.NewSessions(cacheProvider, users)
	authService := service.NewAuth(users, settings, sessions)
	externalAuth := service.NewExternalAuth(authService, settings, sessions)
	communityHandler := NewCommunity(
		service.NewCommunities(repository.NewCommunities(db), settings),
		service.NewStorage(settings, t.TempDir(), "/media"),
		users,
	)
	postService := service.NewPosts(
		repository.NewPosts(db),
		service.NewCommunities(repository.NewCommunities(db), settings),
		settings,
		linkpreview.New(),
		service.NewStorage(settings, t.TempDir(), "/media"),
	)
	postHandler := NewPosts(postService)
	inboxService := service.NewInbox(repository.NewInbox(db), users, settings)
	commentHandler := NewComments(service.NewComments(repository.NewComments(db), postService, inboxService))
	searchHandler := NewSearch(service.NewSearch(repository.NewSearch(db), settings))
	router := NewRouter(
		service.NewSystem("test", db, cacheProvider),
		"test",
		"http://localhost:3000",
		false,
		sessions,
		cacheProvider,
		NewAuth(authService, externalAuth, sessions, settings, "http://localhost:3000", "test"),
		NewAdmin(settings),
		communityHandler,
		postHandler,
		commentHandler,
		searchHandler,
		NewModeration(service.NewModeration(repository.NewModeration(db), service.NewCommunities(repository.NewCommunities(db), settings), inboxService)),
		NewInbox(inboxService),
	)
	return router, users, sessions, settings, func() {
		_ = db.Close()
	}
}

func assertStatus(t *testing.T, router http.Handler, method, path, token, origin, body string, expected int) {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	request.Header.Set("Content-Type", "application/json")
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != expected {
		t.Fatalf("%s %s status = %d, want %d, body = %s", method, path, response.Code, expected, response.Body.String())
	}
}

func TestHardeningHeadersBodyLimitAndSpoofedIP(t *testing.T) {
	router, _, _, _, cleanup := testRouter(t)
	defer cleanup()

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/system/status", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	for header, want := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Cache-Control": "no-store"} {
		if got := response.Header().Get(header); got != want {
			t.Fatalf("%s = %q, want %q", header, got, want)
		}
	}

	oversized := strings.NewReader(`{"email":"` + strings.Repeat("a", 2<<20) + `"}`)
	request = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/auth/login", oversized)
	request.Header.Set("Content-Type", "application/json")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code < 400 || response.Code >= 500 {
		t.Fatalf("oversized body status = %d, want 4xx", response.Code)
	}

	limited := false
	for i := 0; i < 12; i++ {
		request = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
		request.RemoteAddr = "203.0.113.9:4000"
		request.Header.Set("X-Forwarded-For", "198.51.100."+strconv.Itoa(i+1))
		response = httptest.NewRecorder()
		router.ServeHTTP(response, request)
		limited = limited || response.Code == http.StatusTooManyRequests
	}
	if !limited {
		t.Fatal("spoofed X-Forwarded-For bypassed the login rate limit")
	}
}
