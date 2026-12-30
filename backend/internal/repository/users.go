package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/database"
)

var ErrUserExists = errors.New("user already exists")

type StoredUser struct {
	models.User
	PasswordHash string
}

type ExternalIdentity struct {
	Provider string
	Subject  string
	Email    string
}

type UserRepository interface {
	Create(context.Context, StoredUser) (models.User, error)
	FindByEmail(context.Context, string) (StoredUser, error)
	FindByID(context.Context, string) (models.User, error)
	FindByUsername(context.Context, string) (StoredUser, error)
	FindExternal(context.Context, ExternalIdentity) (models.User, error)
	LinkExternal(context.Context, string, ExternalIdentity) error
	AssignRole(context.Context, string, string) error
	RemoveRole(context.Context, string, string) error
	Roles(context.Context, string) ([]string, error)
}

type userRepository struct {
	db database.Store
}

func NewUsers(db database.Store) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user StoredUser) (models.User, error) {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO users (id, email, username, display_name, password_hash, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
`), user.ID, strings.TrimSpace(strings.ToLower(user.Email)), user.Username, user.DisplayName, user.PasswordHash, now, now)
	if err != nil {
		if isUniqueViolation(err) {
			return models.User{}, ErrUserExists
		}
		return models.User{}, err
	}
	if err := r.AssignRole(ctx, user.ID, "user"); err != nil {
		return models.User{}, err
	}
	user.User.CreatedAt = now
	user.User.UpdatedAt = now
	user.User.Roles, err = r.Roles(ctx, user.ID)
	return user.User, err
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (StoredUser, error) {
	return r.scan(ctx, r.db.Rebind("SELECT id, email, username, display_name, COALESCE(password_hash, ''), created_at, updated_at FROM users WHERE email = ?"), strings.TrimSpace(strings.ToLower(email)))
}

func (r *userRepository) FindByID(ctx context.Context, id string) (models.User, error) {
	stored, err := r.scan(ctx, r.db.Rebind("SELECT id, email, username, display_name, COALESCE(password_hash, ''), created_at, updated_at FROM users WHERE id = ?"), id)
	return stored.User, err
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (StoredUser, error) {
	return r.scan(ctx, r.db.Rebind("SELECT id, email, username, display_name, COALESCE(password_hash, ''), created_at, updated_at FROM users WHERE username = ?"), strings.ToLower(username))
}

func (r *userRepository) scan(ctx context.Context, query string, args ...any) (StoredUser, error) {
	var user StoredUser
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.DisplayName,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return StoredUser{}, ErrNotFound
	}
	if err != nil {
		return StoredUser{}, err
	}
	user.Roles, err = r.Roles(ctx, user.ID)
	return user, err
}

func (r *userRepository) FindExternal(ctx context.Context, identity ExternalIdentity) (models.User, error) {
	var userID string
	err := r.db.QueryRowContext(ctx, r.db.Rebind(`
SELECT user_id FROM oauth_identities WHERE provider = ? AND subject = ?
`), identity.Provider, identity.Subject).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	return r.FindByID(ctx, userID)
}

func (r *userRepository) LinkExternal(ctx context.Context, userID string, identity ExternalIdentity) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO oauth_identities (provider, subject, user_id, email)
VALUES (?, ?, ?, ?)
ON CONFLICT (provider, subject) DO NOTHING
`), identity.Provider, identity.Subject, userID, identity.Email)
	return err
}

func (r *userRepository) AssignRole(ctx context.Context, userID, role string) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO user_roles (user_id, role_name) VALUES (?, ?)
ON CONFLICT (user_id, role_name) DO NOTHING
`), userID, role)
	return err
}

func (r *userRepository) RemoveRole(ctx context.Context, userID, role string) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind("DELETE FROM user_roles WHERE user_id = ? AND role_name = ?"), userID, role)
	return err
}

func (r *userRepository) Roles(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, r.db.Rebind(`
SELECT role_name FROM user_roles WHERE user_id = ? ORDER BY role_name
`), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func isUniqueViolation(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique") || strings.Contains(message, "duplicate key")
}

func ValidateUsername(username string) error {
	if len(username) < 3 || len(username) > 24 {
		return fmt.Errorf("username must be between 3 and 24 characters")
	}
	for _, char := range username {
		if !(char >= 'a' && char <= 'z') && !(char >= '0' && char <= '9') && char != '_' {
			return fmt.Errorf("username may contain lowercase letters, numbers, and underscores")
		}
	}
	return nil
}
