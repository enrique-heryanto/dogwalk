package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"dogwalk/internal/app"
	"dogwalk/internal/config"
	"dogwalk/internal/platform/postgres"
	"dogwalk/internal/worker"
)

func main() {
	// for development, load .env file
	godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Stop on Ctrl-C or a deploy's SIGTERM; in-flight runs finish first.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("worker started")
	worker.Run(ctx, app.Jobs(app.WireServices(cfg, db)))
	log.Println("worker stopped")
}
