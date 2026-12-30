package migrations

import (
	"context"
	"testing"

	"github.com/reddeaux/reddeaux/internal/config"
	"github.com/reddeaux/reddeaux/internal/provider/database"
	"github.com/reddeaux/reddeaux/internal/repository"
)

func TestMigrateSQLiteAndReapply(t *testing.T) {
	db, err := database.Open(config.Database{
		Driver:       "sqlite",
		URL:          ":memory:",
		MaxOpenConns: 1,
		MaxIdleConns: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("second migration run: %v", err)
	}
	settings := repository.NewSettings(db)
	if err := settings.Upsert(ctx, repository.Setting{Key: "brand.name", Value: "Reddeaux"}); err != nil {
		t.Fatal(err)
	}
	got, err := settings.Get(ctx, "brand.name")
	if err != nil {
		t.Fatal(err)
	}
	if got.Value != "Reddeaux" {
		t.Fatalf("setting value = %q", got.Value)
	}
}
