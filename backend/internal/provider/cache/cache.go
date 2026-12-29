package cache

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/reddeaux/reddeaux/internal/config"
	"github.com/redis/go-redis/v9"
)

var ErrLockUnavailable = errors.New("distributed lock is unavailable")

type Provider interface {
	Get(context.Context, string) (string, bool, error)
	Set(context.Context, string, string, time.Duration) error
	Delete(context.Context, string) error
	Increment(context.Context, string, time.Duration) (int64, error)
	Lock(context.Context, string, time.Duration) (func() error, error)
	Ping(context.Context) error
	Close() error
	Name() string
}

func Open(cfg config.Cache) (Provider, error) {
	switch cfg.Driver {
	case "memory":
		return &memory{items: make(map[string]item), locks: make(map[string]string)}, nil
	case "redis":
		options, err := redis.ParseURL(cfg.RedisURL)
		if err != nil {
			return nil, fmt.Errorf("parse REDIS_URL: %w", err)
		}
		if options.Password == "" {
			options.Password = cfg.RedisPassword
		}
		return &redisProvider{client: redis.NewClient(options)}, nil
	default:
		return nil, fmt.Errorf("unsupported cache driver %q", cfg.Driver)
	}
}

type item struct {
	value     string
	expiresAt time.Time
}

type memory struct {
	mu    sync.Mutex
	items map[string]item
	locks map[string]string
}

func (m *memory) Get(_ context.Context, key string) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.items[key]
	if !ok {
		return "", false, nil
	}
	if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
		delete(m.items, key)
		return "", false, nil
	}
	return entry.value, true, nil
}

func (m *memory) Set(_ context.Context, key, value string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry := item{value: value}
	if ttl > 0 {
		entry.expiresAt = time.Now().Add(ttl)
	}
	m.items[key] = entry
	return nil
}

func (m *memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	delete(m.items, key)
	m.mu.Unlock()
	return nil
}

func (m *memory) Increment(_ context.Context, key string, ttl time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.items[key]
	if !ok || (!entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt)) {
		entry = item{value: "0"}
	}
	current, err := strconv.ParseInt(entry.value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("increment non-integer cache value %q: %w", key, err)
	}
	current++
	entry.value = strconv.FormatInt(current, 10)
	if ttl > 0 {
		entry.expiresAt = time.Now().Add(ttl)
	}
	m.items[key] = entry
	return current, nil
}

func (m *memory) Lock(_ context.Context, key string, ttl time.Duration) (func() error, error) {
	token, err := randomToken()
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	_, locked := m.locks[key]
	if !locked {
		m.locks[key] = token
	}
	m.mu.Unlock()
	if locked {
		return nil, ErrLockUnavailable
	}
	if ttl > 0 {
		time.AfterFunc(ttl, func() {
			m.mu.Lock()
			if m.locks[key] == token {
				delete(m.locks, key)
			}
			m.mu.Unlock()
		})
	}
	return func() error {
		m.mu.Lock()
		if m.locks[key] == token {
			delete(m.locks, key)
		}
		m.mu.Unlock()
		return nil
	}, nil
}

func (m *memory) Ping(context.Context) error { return nil }
func (m *memory) Close() error               { return nil }
func (m *memory) Name() string               { return "memory" }

type redisProvider struct {
	client *redis.Client
}

func (r *redisProvider) Get(ctx context.Context, key string) (string, bool, error) {
	value, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	return value, err == nil, err
}

func (r *redisProvider) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *redisProvider) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *redisProvider) Increment(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	const script = `local value = redis.call("INCR", KEYS[1]); if value == 1 and ARGV[1] ~= "0" then redis.call("PEXPIRE", KEYS[1], ARGV[1]); end; return value`
	ttlMillis := "0"
	if ttl > 0 {
		ttlMillis = strconv.FormatInt(ttl.Milliseconds(), 10)
	}
	value, err := r.client.Eval(ctx, script, []string{key}, ttlMillis).Int64()
	return value, err
}

func (r *redisProvider) Lock(ctx context.Context, key string, ttl time.Duration) (func() error, error) {
	token, err := randomToken()
	if err != nil {
		return nil, err
	}
	acquired, err := r.client.SetNX(ctx, key, token, ttl).Result()
	if err != nil {
		return nil, err
	}
	if !acquired {
		return nil, ErrLockUnavailable
	}
	return func() error {
		const script = `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end`
		return r.client.Eval(context.Background(), script, []string{key}, token).Err()
	}, nil
}

func (r *redisProvider) Ping(ctx context.Context) error { return r.client.Ping(ctx).Err() }
func (r *redisProvider) Close() error                   { return r.client.Close() }
func (r *redisProvider) Name() string                   { return "redis" }

func randomToken() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("create lock token: %w", err)
	}
	return hex.EncodeToString(raw), nil
}
