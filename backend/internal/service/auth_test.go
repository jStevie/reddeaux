package service

import (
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

func TestLocalRegisterLoginAndSession(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(config.Database{Driver: "sqlite", URL: ":memory:", MaxOpenConns: 1, MaxIdleConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	cacheProvider, err := cache.Open(config.Cache{Driver: "memory"})
	if err != nil {
		t.Fatal(err)
	}
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	cipher, err := secret.New(key)
	if err != nil {
		t.Fatal(err)
	}
	settings := NewSettings(repository.NewSettings(db), cacheProvider, cipher)
	if err := settings.Update(ctx, []SettingUpdate{{Key: "auth.public_registration", Value: "true"}}); err != nil {
		t.Fatal(err)
	}
	sessions := NewSessions(cacheProvider, repository.NewUsers(db))
	auth := NewAuth(repository.NewUsers(db), settings, sessions)
	token, session, err := auth.Register(ctx, models.RegisterRequest{
		Email: "admin@example.com", Username: "admin_user", DisplayName: "Admin", Password: "correct-horse-battery",
	})
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := sessions.Get(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.User.ID != session.User.ID {
		t.Fatalf("session user = %s, want %s", loaded.User.ID, session.User.ID)
	}
	_, _, err = auth.Login(ctx, models.LoginRequest{Email: "admin@example.com", Password: "wrong-password"})
	if err != ErrInvalidCredentials {
		t.Fatalf("Login() error = %v", err)
	}
}
