package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/reddeaux/reddeaux/internal/config"
	"github.com/reddeaux/reddeaux/internal/provider/database"
	"github.com/reddeaux/reddeaux/migrations"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "up" {
		_, _ = fmt.Fprintln(os.Stderr, "usage: migrate up")
		os.Exit(2)
	}
	cfg, err := config.Load()
	if err != nil {
		fail(err)
	}
	db, err := database.Open(cfg.Database)
	if err != nil {
		fail(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := migrations.Migrate(ctx, db); err != nil {
		fail(err)
	}
	_, _ = fmt.Fprintf(os.Stdout, "migrations complete (%s)\n", db.DriverName())
}

func fail(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
