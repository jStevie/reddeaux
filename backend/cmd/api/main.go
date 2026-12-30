package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/reddeaux/reddeaux/internal/config"
	"github.com/reddeaux/reddeaux/internal/handler"
	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/provider/database"
	"github.com/reddeaux/reddeaux/internal/provider/linkpreview"
	"github.com/reddeaux/reddeaux/internal/provider/secret"
	"github.com/reddeaux/reddeaux/internal/repository"
	"github.com/reddeaux/reddeaux/internal/service"
	"github.com/reddeaux/reddeaux/migrations"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	migrationCtx, cancelMigration := context.WithTimeout(context.Background(), 30*time.Second)
	if err := migrations.Migrate(migrationCtx, db); err != nil {
		cancelMigration()
		logger.Error("run migrations", "error", err)
		os.Exit(1)
	}
	cancelMigration()

	cacheProvider, err := cache.Open(cfg.Cache)
	if err != nil {
		logger.Error("open cache", "error", err)
		os.Exit(1)
	}
	defer cacheProvider.Close()

	cipher, err := secret.New(cfg.EncryptionKey)
	if err != nil {
		logger.Error("initialize settings encryption", "error", err)
		os.Exit(1)
	}
	settings := service.NewSettings(repository.NewSettings(db), cacheProvider, cipher)
	users := repository.NewUsers(db)
	sessions := service.NewSessions(cacheProvider, users)
	authService := service.NewAuth(users, settings, sessions)
	externalAuth := service.NewExternalAuth(authService, settings, sessions)
	authHandler := handler.NewAuth(authService, externalAuth, sessions, settings, cfg.FrontendURL, cfg.Environment)
	adminHandler := handler.NewAdmin(settings)
	communities := service.NewCommunities(repository.NewCommunities(db), settings)
	storage := service.NewStorage(settings, cfg.StorageRoot, cfg.MediaBaseURL)
	communityHandler := handler.NewCommunity(communities, storage, users)
	postsRepository := repository.NewPosts(db)
	postService := service.NewPosts(postsRepository, communities, settings, linkpreview.New(), storage)
	postHandler := handler.NewPosts(postService)
	inboxService := service.NewInbox(repository.NewInbox(db), users, settings)
	commentService := service.NewComments(repository.NewComments(db), postService, inboxService)
	moderationService := service.NewModeration(repository.NewModeration(db), communities, inboxService)
	commentHandler := handler.NewComments(commentService)
	searchHandler := handler.NewSearch(service.NewSearch(repository.NewSearch(db), settings))

	system := service.NewSystem(cfg.Environment, db, cacheProvider)
	jobContext, cancelJobs := context.WithCancel(context.Background())
	defer cancelJobs()
	go service.NewJobs(cacheProvider, postsRepository, logger).Start(jobContext)
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.NewRouter(system, cfg.Environment, cfg.AllowedOrigin, cfg.TrustProxy, sessions, cacheProvider, authHandler, adminHandler, communityHandler, postHandler, commentHandler, searchHandler, handler.NewModeration(moderationService), handler.NewInbox(inboxService)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-shutdown
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTime)
		defer cancel()
		logger.Info("shutting down")
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("graceful shutdown", "error", err)
		}
	}()

	logger.Info("api listening", "address", cfg.HTTPAddr, "database", cfg.Database.Driver, "cache", cfg.Cache.Driver)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}
