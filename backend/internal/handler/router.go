package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/reddeaux/reddeaux/internal/service"
)

func NewRouter(system *service.SystemService, mode, allowedOrigin string) http.Handler {
	root := chi.NewRouter()
	root.Use(middleware.RequestID)
	root.Use(middleware.RealIP)
	root.Use(middleware.Recoverer)
	root.Use(middleware.Timeout(15 * time.Second))
	root.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{allowedOrigin},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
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
	})
	return root
}
