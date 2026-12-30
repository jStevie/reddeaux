package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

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

// seed-demo is idempotent: it creates a starter community with rules and
// welcome posts owned by the existing platform administrator (ADMIN_EMAIL).
func main() {
	cfg, err := config.Load()
	if err != nil {
		fail(err)
	}
	email := strings.TrimSpace(strings.ToLower(os.Getenv("ADMIN_EMAIL")))
	if email == "" {
		fail(errors.New("ADMIN_EMAIL is required and must belong to an existing user; run seed-admin first"))
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		fail(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := migrations.Migrate(ctx, db); err != nil {
		fail(err)
	}
	cacheProvider, err := cache.Open(cfg.Cache)
	if err != nil {
		fail(err)
	}
	defer cacheProvider.Close()
	cipher, err := secret.New(cfg.EncryptionKey)
	if err != nil {
		fail(err)
	}

	settings := service.NewSettings(repository.NewSettings(db), cacheProvider, cipher)
	users := repository.NewUsers(db)
	stored, err := users.FindByEmail(ctx, email)
	if err != nil {
		fail(fmt.Errorf("find admin %s: %w", email, err))
	}
	communities := service.NewCommunities(repository.NewCommunities(db), settings)
	storage := service.NewStorage(settings, cfg.StorageRoot, cfg.MediaBaseURL)
	posts := service.NewPosts(repository.NewPosts(db), communities, settings, linkpreview.New(), storage)

	const slug = "welcome"
	if _, err := communities.Get(ctx, slug, stored.User); err == nil {
		_, _ = fmt.Fprintln(os.Stdout, "demo data already present")
		return
	} else if !errors.Is(err, repository.ErrNotFound) {
		fail(err)
	}

	if _, err := communities.Create(ctx, stored.User, models.CreateCommunityRequest{
		Slug:        slug,
		Name:        "Welcome",
		Description: "Introductions, announcements, and feedback for this community.",
		Rules: []models.RuleRequest{
			{Title: "Be kind", Description: "Treat everyone with respect."},
			{Title: "Stay on topic", Description: "Keep posts relevant to the community."},
		},
	}); err != nil {
		fail(err)
	}
	for _, post := range []models.CreatePostRequest{
		{CommunitySlug: slug, PostType: "text", Title: "Welcome to Reddeaux", Body: "This is a **demo** community. Say hello below."},
		{CommunitySlug: slug, PostType: "text", Title: "Community guidelines", Body: "Read the rules in the sidebar before posting."},
	} {
		if _, err := posts.Create(ctx, stored.User, post); err != nil {
			fail(err)
		}
	}
	_, _ = fmt.Fprintln(os.Stdout, "demo community and posts created")
}

func fail(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
