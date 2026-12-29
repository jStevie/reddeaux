package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/reddeaux/reddeaux/internal/config"
	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/provider/database"
	"github.com/reddeaux/reddeaux/internal/provider/secret"
	"github.com/reddeaux/reddeaux/internal/repository"
	"github.com/reddeaux/reddeaux/migrations"
)

func TestCommunityCreationRulesAndMembership(t *testing.T) {
	communityService, users, settings, _, _, cleanup := testCommunityServices(t)
	defer cleanup()
	ctx := context.Background()
	owner, err := users.Create(ctx, repository.StoredUser{User: models.User{
		ID: "owner", Email: "owner@example.com", Username: "owner_user", DisplayName: "Owner",
	}})
	if err != nil {
		t.Fatal(err)
	}
	member, err := users.Create(ctx, repository.StoredUser{User: models.User{
		ID: "member", Email: "member@example.com", Username: "member_user", DisplayName: "Member",
	}})
	if err != nil {
		t.Fatal(err)
	}
	created, err := communityService.Create(ctx, owner, models.CreateCommunityRequest{
		Slug: "test_space", Name: "Test Space", Description: "A test", Rules: []models.RuleRequest{
			{Title: "Be kind", Description: "Respect other members."},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	rules, err := communityService.Rules(ctx, created.Slug, member)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 || rules[0].Title != "Be kind" {
		t.Fatalf("rules = %+v", rules)
	}
	joined, err := communityService.Join(ctx, created.Slug, member)
	if err != nil {
		t.Fatal(err)
	}
	if !joined.Joined || joined.MemberCount != 2 {
		t.Fatalf("joined community = %+v", joined)
	}
	routing, err := communityService.Routing(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if routing.CommunityPrefix != "r" || routing.UserPrefix != "u" {
		t.Fatalf("routing = %+v", routing)
	}
	if err := settings.Update(ctx, []SettingUpdate{{Key: "routing.user_prefix", Value: "r"}}); err == nil {
		t.Fatal("duplicate routing prefix was accepted")
	}
}

func TestLocalStorageValidatesAndPersistsMedia(t *testing.T) {
	_, _, settings, storage, _, cleanup := testCommunityServices(t)
	defer cleanup()
	invalid := []byte("not an image")
	if _, err := storage.Upload(context.Background(), bytes.NewReader(invalid), int64(len(invalid)), "text/plain"); err != ErrMIMEType {
		t.Fatalf("Upload() error = %v", err)
	}
	png := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 0}
	object, err := storage.Upload(context.Background(), bytes.NewReader(png), int64(len(png)), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	reader, contentType, err := storage.Open(context.Background(), object.Key)
	if err != nil {
		t.Fatal(err)
	}
	_ = reader.Close()
	if !strings.HasSuffix(object.Key, ".png") || contentType != "image/png" {
		t.Fatalf("object = %+v, content type = %q", object, contentType)
	}
	_ = settings
}

func testCommunityServices(t *testing.T) (*CommunityService, repository.UserRepository, *SettingsService, *StorageService, database.Store, func()) {
	t.Helper()
	db, err := database.Open(config.Database{Driver: "sqlite", URL: ":memory:", MaxOpenConns: 1, MaxIdleConns: 1})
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
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	cipher, err := secret.New(key)
	if err != nil {
		t.Fatal(err)
	}
	settings := NewSettings(repository.NewSettings(db), cacheProvider, cipher)
	users := repository.NewUsers(db)
	community := NewCommunities(repository.NewCommunities(db), settings)
	storage := NewStorage(settings, t.TempDir(), "/media")
	return community, users, settings, storage, db, func() { _ = db.Close() }
}
