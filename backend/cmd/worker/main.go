package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
	"github.com/joho/godotenv"

	"dogwalk/internal/app"
	"dogwalk/internal/config"
	"dogwalk/internal/platform/postgres"
	"dogwalk/internal/platform/redis"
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

	rdb, err := redis.Connect(ctx, cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}
	defer rdb.Close()

	services := app.WireServices(cfg, db, rdb)

	// Push notification tasks, queued by Notify in either process.
	tasks := asynq.NewServerFromRedisClient(rdb, asynq.Config{Concurrency: 10})
	if err := tasks.Start(app.TaskHandlers(services)); err != nil {
		log.Fatal(err)
	}
	// Runs after worker.Run returns: waits for in-flight tasks, and requeues
	// any that don't finish in time.
	defer tasks.Shutdown()

	log.Println("worker started")
	worker.Run(ctx, app.Jobs(services))
	log.Println("worker stopped")
}
