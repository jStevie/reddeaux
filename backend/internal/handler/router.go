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

func NewRouter(system *service.SystemService, mode, allowedOrigin string, trustProxy bool, sessions *service.SessionService, cacheProvider cache.Provider, auth *AuthHandler, admin *AdminHandler, communities *CommunityHandler, posts *PostHandler, comments *CommentHandler, search *SearchHandler, moderation *ModerationHandler, inbox *InboxHandler) http.Handler {
	root := chi.NewRouter()
	root.Use(middleware.RequestID)
	if trustProxy {
		root.Use(middleware.RealIP)
	}
	root.Use(SecurityHeaders)
	root.Use(LimitBody(1<<20, "/api/v1/media"))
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
	root.Get("/media/*", communities.Media)
	root.Route("/api/v1", func(api chi.Router) {
		api.Get("/system/status", systemHandler.Status)
		api.Get("/routing", communities.Routing)
		api.With(RateLimit(cacheProvider, "search", 120, time.Minute)).Get("/search", search.Search)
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
		api.Get("/communities", communities.List)
		api.With(RequireSession).Post("/communities", communities.Create)
		api.Get("/communities/{slug}", communities.Get)
		api.With(RequireSession).Post("/communities/{slug}/join", communities.Join)
		api.With(RequireSession).Delete("/communities/{slug}/membership", communities.Leave)
		api.Get("/communities/{slug}/rules", communities.Rules)
		api.With(RequireSession).Put("/communities/{slug}/rules", communities.ReplaceRules)
		api.Get("/communities/{slug}/flairs", communities.Flairs)
		api.With(RequireSession).Post("/communities/{slug}/flairs", communities.CreateFlair)
		api.With(RequireSession).Put("/communities/{slug}/flair", communities.AssignUserFlair)
		api.With(RequireSession).Post("/media", communities.Upload)
		api.Get("/posts", posts.List)
		api.With(RequireSession).Post("/posts", posts.Create)
		api.Get("/posts/{postID}", posts.Get)
		api.With(RequireSession).Post("/posts/{postID}/vote", posts.Vote)
		api.Get("/posts/{postID}/comments", comments.Tree)
		api.With(RequireSession, RateLimit(cacheProvider, "comment", 30, time.Minute)).Post("/posts/{postID}/comments", comments.Create)
		api.With(RequireSession).Post("/comments/{commentID}/vote", comments.Vote)
		api.With(RequireSession, RateLimit(cacheProvider, "report", 20, time.Hour)).Post("/posts/{postID}/report", moderation.ReportPost)
		api.With(RequireSession, RateLimit(cacheProvider, "report", 20, time.Hour)).Post("/comments/{commentID}/report", moderation.ReportComment)
		api.With(RequireSession).Post("/moderation/posts/{postID}/{action}", moderation.ActPost)
		api.With(RequireSession).Post("/moderation/comments/{commentID}/{action}", moderation.ActComment)
		api.With(RequireSession).Get("/communities/{slug}/reports", moderation.Reports)
		api.With(RequireSession).Post("/communities/{slug}/reports/{reportID}/resolve", moderation.Resolve)
		api.With(RequireSession).Get("/communities/{slug}/modlog", moderation.Log)
		api.Route("/inbox", func(inboxRoutes chi.Router) {
			inboxRoutes.Use(RequireSession)
			inboxRoutes.Get("/", inbox.List)
			inboxRoutes.Get("/unread-count", inbox.UnreadCount)
			inboxRoutes.Post("/read-all", inbox.MarkAllRead)
			inboxRoutes.Post("/{notificationID}/read", inbox.MarkRead)
		})
		api.Route("/messages", func(messageRoutes chi.Router) {
			messageRoutes.Use(RequireSession)
			messageRoutes.Get("/", inbox.Conversations)
			messageRoutes.With(RateLimit(cacheProvider, "dm", 30, time.Minute)).Post("/", inbox.Send)
			messageRoutes.Get("/{username}", inbox.Thread)
		})
		api.Get("/@{username}", communities.UserAt)
		api.Get("/{prefix}/{slug}", communities.Dynamic)
	})
	return root
}
