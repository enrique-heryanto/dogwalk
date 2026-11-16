package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/hibiken/asynq"
)

// TaskPushSend sends one Message to one subscription (cmd/worker runs it).
const TaskPushSend = "push:send"

const (
	// pushTTL is how long a push is still worth delivering: the walker's
	// acceptance window. It bounds both asynq's retries (Deadline) and how long
	// the push service holds it for an offline device (the TTL header).
	pushTTL      = 20 * time.Minute
	pushMaxRetry = 5
	pushTimeout  = 30 * time.Second
)

type pushTask struct {
	SubscriptionID int64   `json:"subscription_id"`
	UserID         int64   `json:"user_id"`
	Message        Message `json:"message"`
}

// ProcessPush is the asynq handler for TaskPushSend. A nil return finishes
// the task; an error retries it, unless it wraps asynq.SkipRetry.
func (s *Service) ProcessPush(ctx context.Context, t *asynq.Task) error {
	var task pushTask
	if err := json.Unmarshal(t.Payload(), &task); err != nil {
		return fmt.Errorf("decode push task: %v: %w", err, asynq.SkipRetry)
	}

	sub, found, err := s.repo.GetByID(ctx, task.SubscriptionID)
	if err != nil {
		return fmt.Errorf("load subscription %d: %w", task.SubscriptionID, err)
	}
	// Gone (logged out, expired), or the browser was re-registered by another
	// account since this was queued: never deliver to the wrong person.
	if !found || sub.UserID != task.UserID {
		return nil
	}

	status, err := s.sender.Send(ctx, sub, task.Message)
	if err != nil {
		return fmt.Errorf("send to subscription %d: %w", sub.ID, err)
	}
	switch {
	case status >= 200 && status < 300:
		return nil
	case status == http.StatusNotFound || status == http.StatusGone:
		// The browser unsubscribed or the subscription expired.
		if err := s.repo.DeleteByID(ctx, sub.ID); err != nil {
			return fmt.Errorf("delete expired subscription %d: %w", sub.ID, err)
		}
		return nil
	case status == http.StatusTooManyRequests || status >= 500:
		return fmt.Errorf("push service returned %d for subscription %d", status, sub.ID)
	default:
		// Our request is wrong (bad payload, VAPID mismatch): a retry can't help.
		log.Printf("notification: push service returned %d for subscription %d, dropping", status, sub.ID)
		return fmt.Errorf("push service returned %d: %w", status, asynq.SkipRetry)
	}
}

// VAPIDKeys is the sender identity every request is signed with (base64url
// keys, Subject a mailto: or https: contact).
type VAPIDKeys struct {
	PublicKey  string
	PrivateKey string
	Subject    string
}

type webPushSender struct {
	vapid  VAPIDKeys
	client *http.Client
}

// NewWebPushSender shares one HTTP client, so connections to each push
// service are reused.
func NewWebPushSender(vapid VAPIDKeys) *webPushSender {
	return &webPushSender{vapid: vapid, client: &http.Client{Timeout: 10 * time.Second}}
}

func (w *webPushSender) Send(ctx context.Context, sub Subscription, msg Message) (int, error) {
	payload, err := json.Marshal(msg)
	if err != nil {
		return 0, err
	}
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		HTTPClient:      w.client,
		Subscriber:      strings.TrimPrefix(w.vapid.Subject, "mailto:"), // the library adds mailto: back
		VAPIDPublicKey:  w.vapid.PublicKey,
		VAPIDPrivateKey: w.vapid.PrivateKey,
		TTL:             int(pushTTL.Seconds()),
		Topic:           msg.Tag,
		Urgency:         webpush.UrgencyHigh,
	})
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}
