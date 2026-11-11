package main

import (
	"context"
	"log"

	"dogwalk/internal/app"
	"dogwalk/internal/config"
	"dogwalk/internal/platform/postgres"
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

	srv := server.New(cfg.CORSOrigins)
	app.Wire(cfg, db, srv)

	if err := srv.Run(cfg.Addr()); err != nil {
		log.Fatal(err)
	}
}
