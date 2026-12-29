package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/service"
)

func NewRouter(system *service.SystemService, mode, allowedOrigin string, sessions *service.SessionService, cacheProvider cache.Provider, auth *AuthHandler, admin *AdminHandler) http.Handler {
	root := chi.NewRouter()
	root.Use(middleware.RequestID)
	root.Use(middleware.RealIP)
	root.Use(middleware.Recoverer)
	root.Use(middleware.Timeout(15 * time.Second))
	root.Use(CSRFProtection(allowedOrigin))
	root.Use(SessionMiddleware(sessions))
	root.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{allowedOrigin},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"X-Request-Id"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	systemHandler := NewSystem(system, mode)
	root.Get("/healthz", systemHandler.Health)
	root.Get("/readyz", systemHandler.Ready)
	root.Route("/api/v1", func(api chi.Router) {
		api.Get("/system/status", systemHandler.Status)
		api.Route("/auth", func(authRoutes chi.Router) {
			authRoutes.Get("/methods", auth.Methods)
			authRoutes.With(RateLimit(cacheProvider, "login", 10, 15*time.Minute)).Post("/login", auth.Login)
			authRoutes.With(RateLimit(cacheProvider, "register", 5, time.Hour)).Post("/register", auth.Register)
			authRoutes.With(RequireSession).Get("/me", auth.Me)
			authRoutes.With(RequireSession).Delete("/logout", auth.Logout)
			authRoutes.Get("/oidc/start", auth.BeginOIDC)
			authRoutes.Get("/oidc/callback", auth.CompleteOIDC)
			authRoutes.Get("/github/start", auth.BeginGitHub)
			authRoutes.Get("/github/callback", auth.CompleteGitHub)
			authRoutes.With(RateLimit(cacheProvider, "ecosystem-login", 30, time.Minute)).Post("/ecosystem/token", auth.Ecosystem)
		})
		api.With(RequireRole("platform_admin")).Route("/admin/settings", func(settings chi.Router) {
			settings.Get("/", admin.ListSettings)
			settings.Patch("/", admin.UpdateSettings)
		})
	})
	return root
}
