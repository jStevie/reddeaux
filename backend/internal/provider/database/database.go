package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

type Store interface {
	PingContext(context.Context) error
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
	BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
	Close() error
	DriverName() string
	Rebind(string) string
	SQLDB() *sql.DB
}

type store struct {
	db     *sql.DB
	driver string
}

func Open(cfg config.Database) (Store, error) {
	driver, dsn, err := normalize(cfg.Driver, cfg.URL)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s database: %w", cfg.Driver, err)
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLife)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping %s database: %w", cfg.Driver, err)
	}
	return &store{db: db, driver: cfg.Driver}, nil
}

func normalize(driver, dsn string) (string, string, error) {
	switch driver {
	case "sqlite":
		if err := ensureSQLiteDirectory(dsn); err != nil {
			return "", "", err
		}
		if strings.Contains(dsn, "?") {
			return "sqlite", dsn + "&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", nil
		}
		return "sqlite", dsn + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", nil
	case "postgres", "supabase":
		return "pgx", dsn, nil
	default:
		return "", "", fmt.Errorf("unsupported database driver %q", driver)
	}
}

func ensureSQLiteDirectory(dsn string) error {
	if dsn == ":memory:" || strings.HasPrefix(dsn, "file:") {
		return nil
	}
	path := dsn
	if index := strings.Index(path, "?"); index >= 0 {
		path = path[:index]
	}
	dir := filepath.Dir(path)
	if dir == "." {
		return nil
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create sqlite directory: %w", err)
	}
	return nil
}

func (s *store) PingContext(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *store) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return s.db.ExecContext(ctx, query, args...)
}

func (s *store) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return s.db.QueryContext(ctx, query, args...)
}

func (s *store) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return s.db.QueryRowContext(ctx, query, args...)
}

func (s *store) BeginTx(ctx context.Context, options *sql.TxOptions) (*sql.Tx, error) {
	return s.db.BeginTx(ctx, options)
}

func (s *store) Close() error {
	return s.db.Close()
}

func (s *store) DriverName() string {
	return s.driver
}

func (s *store) Rebind(query string) string {
	if s.driver != "postgres" && s.driver != "supabase" {
		return query
	}
	var builder strings.Builder
	builder.Grow(len(query) + 8)
	number := 1
	for _, char := range query {
		if char == '?' {
			_, _ = fmt.Fprintf(&builder, "$%d", number)
			number++
			continue
		}
		builder.WriteRune(char)
	}
	return builder.String()
}

func (s *store) SQLDB() *sql.DB {
	return s.db
}
