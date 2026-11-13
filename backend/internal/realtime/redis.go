package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	goredis "github.com/redis/go-redis/v9"
)

// shortcut: one channel, so every API process receives every event and drops
// the ones for users it holds no connection for; switch to per-user channels
// if the number of processes or the event volume grows.
const redisChannel = "realtime:events"

// RedisBroker publishes events through Redis pub/sub so a connection on any
// API process receives them, wherever they were published.
type RedisBroker struct {
	rdb *goredis.Client
	hub *hub
}

func NewRedisBroker(rdb *goredis.Client) *RedisBroker {
	return &RedisBroker{rdb: rdb, hub: newHub()}
}

// Start subscribes to the channel and waits for Redis to confirm, so an
// unreachable Redis fails startup instead of silently dropping every event.
// Delivery then runs in the background until ctx ends.
func (b *RedisBroker) Start(ctx context.Context) error {
	ps := b.rdb.Subscribe(ctx, redisChannel)
	if _, err := ps.Receive(ctx); err != nil {
		ps.Close()
		return fmt.Errorf("realtime: subscribe to %s: %w", redisChannel, err)
	}

	go func() {
		defer ps.Close()
		// shortcut: go-redis resubscribes silently after a dropped connection,
		// and events published meanwhile are lost; clients only catch up on
		// their next refetch. Add replay if that gap starts to matter.
		msgs := ps.Channel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgs:
				if !ok {
					return
				}
				var ev Event
				if err := json.Unmarshal([]byte(msg.Payload), &ev); err != nil {
					log.Printf("realtime: skipping malformed event: %v", err)
					continue
				}
				b.hub.deliver(ev)
			}
		}
	}()
	return nil
}

// Publish sends data as an event of type typ to every connection userID has
// open, on any process.
func (b *RedisBroker) Publish(ctx context.Context, userID int64, typ string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("realtime: marshal %s data: %w", typ, err)
	}
	msg, err := json.Marshal(Event{UserID: userID, Type: typ, Data: raw})
	if err != nil {
		return fmt.Errorf("realtime: marshal %s event: %w", typ, err)
	}
	if err := b.rdb.Publish(ctx, redisChannel, msg).Err(); err != nil {
		return fmt.Errorf("realtime: publish %s: %w", typ, err)
	}
	return nil
}

func (b *RedisBroker) Subscribe(userID int64) (<-chan Event, func()) {
	return b.hub.subscribe(userID)
}
