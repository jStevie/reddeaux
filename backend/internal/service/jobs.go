package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/repository"
)

type Jobs struct {
	cache  cache.Provider
	posts  repository.PostRepository
	logger *slog.Logger
}

func NewJobs(cacheProvider cache.Provider, posts repository.PostRepository, logger *slog.Logger) *Jobs {
	return &Jobs{cache: cacheProvider, posts: posts, logger: logger}
}

func (j *Jobs) RecalculateHot(ctx context.Context) {
	unlock, err := j.cache.Lock(ctx, "job:hot-score", 5*time.Minute)
	if errors.Is(err, cache.ErrLockUnavailable) {
		return
	}
	if err != nil {
		j.logger.Error("acquire hot-score job lock", "error", err)
		return
	}
	defer func() {
		if err := unlock(); err != nil {
			j.logger.Error("release hot-score job lock", "error", err)
		}
	}()
	updated, err := j.posts.RecalculateHot(ctx, 10_000)
	if err != nil {
		j.logger.Error("recalculate hot scores", "error", err)
		return
	}
	j.logger.Info("hot scores recalculated", "posts", updated)
}

func (j *Jobs) Start(ctx context.Context) {
	j.RecalculateHot(ctx)
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			j.RecalculateHot(ctx)
		}
	}
}
