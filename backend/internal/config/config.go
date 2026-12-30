package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment   string
	HTTPAddr      string
	ShutdownTime  time.Duration
	Database      Database
	Cache         Cache
	EncryptionKey string
	AllowedOrigin string
	TrustProxy    bool
	FrontendURL   string
	StorageRoot   string
	MediaBaseURL  string
}

type Database struct {
	Driver       string
	URL          string
	MaxOpenConns int
	MaxIdleConns int
	ConnMaxLife  time.Duration
}

type Cache struct {
	Driver        string
	RedisURL      string
	RedisPassword string
}

func Load() (Config, error) {
	shutdown, err := duration("SHUTDOWN_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}
	connLifetime, err := duration("DB_CONN_MAX_LIFETIME", 30*time.Minute)
	if err != nil {
		return Config{}, err
	}
	maxOpen, err := integer("DB_MAX_OPEN_CONNS", 20)
	if err != nil {
		return Config{}, err
	}
	maxIdle, err := integer("DB_MAX_IDLE_CONNS", 5)
	if err != nil {
		return Config{}, err
	}

	databaseDriver := strings.ToLower(value("DB_DRIVER", "sqlite"))
	switch databaseDriver {
	case "sqlite", "postgres", "supabase":
	default:
		return Config{}, fmt.Errorf("unsupported DB_DRIVER %q", databaseDriver)
	}

	cacheDriver := strings.ToLower(value("CACHE_DRIVER", "memory"))
	switch cacheDriver {
	case "memory", "redis":
	default:
		return Config{}, fmt.Errorf("unsupported CACHE_DRIVER %q", cacheDriver)
	}

	databaseURL := value("DATABASE_URL", "")
	if databaseURL == "" {
		if databaseDriver == "sqlite" {
			databaseURL = "data/reddeaux.db"
		} else {
			return Config{}, fmt.Errorf("DATABASE_URL is required for %s", databaseDriver)
		}
	}

	redisURL := value("REDIS_URL", "redis://localhost:6379/0")
	if cacheDriver == "redis" && redisURL == "" {
		return Config{}, fmt.Errorf("REDIS_URL is required for redis cache")
	}

	return Config{
		Environment:   value("APP_ENV", "development"),
		HTTPAddr:      value("HTTP_ADDR", ":8080"),
		ShutdownTime:  shutdown,
		AllowedOrigin: value("ALLOWED_ORIGIN", "http://localhost:3000"),
		TrustProxy:    strings.EqualFold(value("TRUST_PROXY", "false"), "true"),
		FrontendURL:   value("FRONTEND_URL", "http://localhost:3000"),
		StorageRoot:   value("STORAGE_LOCAL_ROOT", "data/media"),
		MediaBaseURL:  value("MEDIA_BASE_URL", "/media"),
		EncryptionKey: value("SETTINGS_ENCRYPTION_KEY", ""),
		Database: Database{
			Driver:       databaseDriver,
			URL:          databaseURL,
			MaxOpenConns: maxOpen,
			MaxIdleConns: maxIdle,
			ConnMaxLife:  connLifetime,
		},
		Cache: Cache{
			Driver:        cacheDriver,
			RedisURL:      redisURL,
			RedisPassword: value("REDIS_PASSWORD", ""),
		},
	}, nil
}

func value(key, fallback string) string {
	if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
		return raw
	}
	return fallback
}

func duration(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration: %w", key, err)
	}
	return parsed, nil
}

func integer(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed < 1 {
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}
	return parsed, nil
}
