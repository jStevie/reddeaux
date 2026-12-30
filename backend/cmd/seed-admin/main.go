package main

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/config"
	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/database"
	"github.com/reddeaux/reddeaux/internal/repository"
	"github.com/reddeaux/reddeaux/internal/service"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fail(err)
	}
	email := strings.TrimSpace(strings.ToLower(os.Getenv("ADMIN_EMAIL")))
	username := strings.TrimSpace(strings.ToLower(os.Getenv("ADMIN_USERNAME")))
	displayName := strings.TrimSpace(os.Getenv("ADMIN_DISPLAY_NAME"))
	password := os.Getenv("ADMIN_PASSWORD")
	if email == "" || username == "" || displayName == "" || password == "" {
		fail(errors.New("ADMIN_EMAIL, ADMIN_USERNAME, ADMIN_DISPLAY_NAME, and ADMIN_PASSWORD are required"))
	}
	if _, err := mail.ParseAddress(email); err != nil {
		fail(errors.New("ADMIN_EMAIL must be a valid email address"))
	}
	if err := repository.ValidateUsername(username); err != nil {
		fail(err)
	}
	if len(password) < 12 || len(password) > 128 {
		fail(errors.New("ADMIN_PASSWORD must contain between 12 and 128 characters"))
	}

	db, err := database.Open(cfg.Database)
	if err != nil {
		fail(err)
	}
	defer db.Close()
	users := repository.NewUsers(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	stored, err := users.FindByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if hashErr != nil {
			fail(hashErr)
		}
		id, idErr := service.NewID()
		if idErr != nil {
			fail(idErr)
		}
		user, createErr := users.Create(ctx, repository.StoredUser{
			User:         modelsUser(id, email, username, displayName),
			PasswordHash: string(hash),
		})
		if createErr != nil {
			fail(createErr)
		}
		stored.User = user
	} else if err != nil {
		fail(err)
	}
	if err := users.AssignRole(ctx, stored.ID, "platform_admin"); err != nil {
		fail(err)
	}
	_, _ = fmt.Fprintf(os.Stdout, "platform admin ready: %s\n", stored.Email)
}

func modelsUser(id, email, username, displayName string) models.User {
	return models.User{ID: id, Email: email, Username: username, DisplayName: displayName}
}

func fail(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
