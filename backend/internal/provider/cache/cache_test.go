package cache

import (
	"context"
	"testing"
	"time"

	"github.com/reddeaux/reddeaux/internal/config"
)

func TestMemoryProvider(t *testing.T) {
	provider, err := Open(config.Cache{Driver: "memory"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := provider.Set(ctx, "key", "value", time.Minute); err != nil {
		t.Fatal(err)
	}
	value, found, err := provider.Get(ctx, "key")
	if err != nil || !found || value != "value" {
		t.Fatalf("Get() = %q, %v, %v", value, found, err)
	}
}

func TestMemoryLockIsExclusiveAndReleases(t *testing.T) {
	provider, err := Open(config.Cache{Driver: "memory"})
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := provider.Lock(context.Background(), "job", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Lock(context.Background(), "job", time.Minute); err != ErrLockUnavailable {
		t.Fatalf("second Lock() error = %v, want %v", err, ErrLockUnavailable)
	}
	if err := unlock(); err != nil {
		t.Fatal(err)
	}
	unlock, err = provider.Lock(context.Background(), "job", time.Minute)
	if err != nil {
		t.Fatalf("Lock() after unlock = %v", err)
	}
	_ = unlock()
}

func TestMemoryIncrementIsAtomic(t *testing.T) {
	provider, err := Open(config.Cache{Driver: "memory"})
	if err != nil {
		t.Fatal(err)
	}
	for expected := int64(1); expected <= 3; expected++ {
		value, err := provider.Increment(context.Background(), "counter", time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if value != expected {
			t.Fatalf("Increment() = %d, want %d", value, expected)
		}
	}
}
