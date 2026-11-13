package main

import (
	"context"
	"log"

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

	if err := srv.Run(cfg.Addr()); err != nil {
		log.Fatal(err)
	}
}
