package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/reddeaux/reddeaux/internal/provider/database"
)

var ErrNotFound = errors.New("record not found")

type Setting struct {
	Key       string
	Value     string
	IsSecret  bool
	UpdatedAt time.Time
}

type SettingsRepository interface {
	Get(context.Context, string) (Setting, error)
	Upsert(context.Context, Setting) error
}

type settingsRepository struct {
	db database.Store
}

func NewSettings(db database.Store) SettingsRepository {
	return &settingsRepository{db: db}
}

func (r *settingsRepository) Get(ctx context.Context, key string) (Setting, error) {
	var setting Setting
	err := r.db.QueryRowContext(
		ctx,
		r.db.Rebind("SELECT key, value, is_secret, updated_at FROM system_settings WHERE key = ?"),
		key,
	).Scan(&setting.Key, &setting.Value, &setting.IsSecret, &setting.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Setting{}, ErrNotFound
	}
	return setting, err
}

func (r *settingsRepository) Upsert(ctx context.Context, setting Setting) error {
	_, err := r.db.ExecContext(ctx, r.db.Rebind(`
INSERT INTO system_settings (key, value, is_secret, updated_at)
VALUES (?, ?, ?, CURRENT_TIMESTAMP)
ON CONFLICT(key) DO UPDATE SET
	value = EXCLUDED.value,
	is_secret = EXCLUDED.is_secret,
	updated_at = CURRENT_TIMESTAMP
`), setting.Key, setting.Value, setting.IsSecret)
	return err
}
