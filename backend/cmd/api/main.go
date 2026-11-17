package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"dogwalk/internal/app"
	"dogwalk/internal/config"
	"dogwalk/internal/platform/postgres"
	"dogwalk/internal/platform/redis"
	"dogwalk/internal/server"
	"github.com/joho/godotenv"
)

func main() {
	// for development, load .env file
	godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	db, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rdb, err := redis.Connect(ctx, cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}
	defer rdb.Close()

	srv := server.New(cfg.CORSOrigins)
	if err := app.Wire(ctx, cfg, db, rdb, srv); err != nil {
		log.Fatal(err)
	}

	// Stop on Ctrl-C or a deploy's SIGTERM; in-flight requests finish first.
	// Only Run gets this ctx, so the realtime broker keeps relaying meanwhile.
	runCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(runCtx, cfg.Addr()); err != nil {
		log.Fatal(err)
	}
}
