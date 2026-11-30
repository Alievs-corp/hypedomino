package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Alievs-corp/hypedomino/server/internal/adminapi"
	"github.com/Alievs-corp/hypedomino/server/internal/db"
	"github.com/Alievs-corp/hypedomino/server/internal/objectstore"
)

const urlLifetime = 15 * time.Minute

var errConfig = errors.New("HD_DATABASE_URL and HD_ASSET_STORE_URL are required")

type settings struct {
	databaseURL string
	store       objectstore.Config
}

func settingsFrom(env func(string) string) (settings, error) {
	s := settings{databaseURL: env("HD_DATABASE_URL"), store: objectstore.Config{
		BaseURL:   env("HD_ASSET_STORE_URL"),
		Region:    env("HD_ASSET_STORE_REGION"),
		AccessKey: env("HD_ASSET_STORE_ACCESS_KEY"),
		SecretKey: env("HD_ASSET_STORE_SECRET_KEY"),
		URLTTL:    urlLifetime,
	}}
	if s.databaseURL == "" || s.store.BaseURL == "" {
		return settings{}, errConfig
	}
	return s, nil
}

func main() {
	config, err := settingsFrom(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if err := run(ctx, config, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, config settings, out io.Writer) error {
	store, err := objectstore.New(config.store)
	if err != nil {
		return err
	}
	pool, err := db.Open(ctx, config.databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	_, err = adminapi.BackfillTableContrast(ctx, pool, store, time.Now(), out)
	return err
}
