package service

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/reddeaux/reddeaux/internal/config"
	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/repository"
)

type blockingPosts struct {
	repository.PostRepository
	started chan struct{}
	release chan struct{}
	runs    atomic.Int32
}

func (b *blockingPosts) RecalculateHot(context.Context, int) (int, error) {
	b.runs.Add(1)
	b.started <- struct{}{}
	<-b.release
	return 0, nil
}

func TestHotScoreJobRunsOnceAcrossReplicas(t *testing.T) {
	shared, err := cache.Open(config.Cache{Driver: "memory"})
	if err != nil {
		t.Fatal(err)
	}
	defer shared.Close()
	posts := &blockingPosts{started: make(chan struct{}, 8), release: make(chan struct{})}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		NewJobs(shared, posts, logger).RecalculateHot(context.Background())
	}()
	<-posts.started

	// Replicas sharing the cache must skip while the first holds the lock.
	for i := 0; i < 5; i++ {
		NewJobs(shared, posts, logger).RecalculateHot(context.Background())
	}
	close(posts.release)
	wg.Wait()
	if runs := posts.runs.Load(); runs != 1 {
		t.Fatalf("job ran %d times concurrently, want 1", runs)
	}
}
