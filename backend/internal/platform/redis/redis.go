// Package redis connects to Redis, which carries realtime events between
// processes (internal/realtime.RedisBroker) and the asynq push notification
// queue (internal/notification).
package redis

import (
	"context"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
)

// Connect builds a client from REDIS_URL (redis://host:port/db) and pings it,
// so a wrong URL or a down server fails at startup.
func Connect(ctx context.Context, url string) (*goredis.Client, error) {
	opts, err := goredis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse REDIS_URL: %w", err)
	}
	rdb := goredis.NewClient(opts)
	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return rdb, nil
}
