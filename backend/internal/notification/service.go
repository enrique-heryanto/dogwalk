package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/hibiken/asynq"
)

type Repository interface {
	Upsert(ctx context.Context, s NewSubscription) error
	Delete(ctx context.Context, userID int64, endpoint string) error
	ListIDsByUser(ctx context.Context, userID int64) ([]int64, error)
	GetByID(ctx context.Context, id int64) (Subscription, bool, error)
	DeleteByID(ctx context.Context, id int64) error
}

// Enqueuer is the slice of *asynq.Client Notify needs.
type Enqueuer interface {
	EnqueueContext(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
}

// Sender delivers one message to one subscription through its push service
// and reports the push service's HTTP status.
type Sender interface {
	Send(ctx context.Context, sub Subscription, msg Message) (status int, err error)
}

type SubscribeParams struct {
	UserID   int64
	Endpoint string
	P256dh   string
	Auth     string
}

// Service stores Web Push subscriptions and sends to them: Notify enqueues
// one asynq task per subscription, ProcessPush (run by cmd/worker) sends it.
type Service struct {
	repo   Repository
	queue  Enqueuer
	sender Sender
}

func NewService(repo Repository, queue Enqueuer, sender Sender) *Service {
	return &Service{repo: repo, queue: queue, sender: sender}
}

// Notify pushes to every browser userID turned notifications on in. It's
// best-effort (booking.Notifier, chat.Notifier): the booking or message is
// already saved and the push only points at it, so failures are logged.
func (s *Service) Notify(ctx context.Context, userID int64, kind, message string, bookingID int64) {
	ids, err := s.repo.ListIDsByUser(ctx, userID)
	if err != nil {
		log.Printf("notification: list subscriptions of user %d: %v", userID, err)
		return
	}
	msg := newMessage(kind, message, bookingID)
	// One task per browser, so a retry never re-sends to browsers that
	// already got it.
	for _, id := range ids {
		payload, err := json.Marshal(pushTask{SubscriptionID: id, UserID: userID, Message: msg})
		if err != nil {
			log.Printf("notification: encode push for subscription %d: %v", id, err)
			continue
		}
		_, err = s.queue.EnqueueContext(ctx, asynq.NewTask(TaskPushSend, payload),
			asynq.MaxRetry(pushMaxRetry),
			asynq.Timeout(pushTimeout),
			asynq.Deadline(time.Now().Add(pushTTL)),
		)
		if err != nil {
			log.Printf("notification: enqueue %s push for subscription %d: %v", kind, id, err)
		}
	}
}

// titles by Notify kind; booking's call sites write the body text.
var titles = map[string]string{
	"booking_request":       "New walk request",
	"booking_accepted":      "Walk confirmed",
	"booking_rejected":      "Walk request declined",
	"booking_cancelled":     "Walk cancelled",
	"booking_expired":       "Walk request expired",
	"payment_late_refunded": "Payment refunded",
	"walk_started":          "Walk started",
	"walk_late":             "Walk running late",
	"walk_end_reminder":     "Time to end the walk",
	"walk_completed":        "Walk completed",
	"walk_no_show":          "Walk cancelled",
	"owner_missing":         "Your walker is waiting",
	"owner_no_show":         "Walk cancelled",
	"chat_message":          "New message",
}

// newMessage links a chat message to its thread and everything else to the
// booking; the paths mirror the frontend's config/paths.ts.
func newMessage(kind, body string, bookingID int64) Message {
	title, ok := titles[kind]
	if !ok {
		title = "Dogwalk"
	}
	if kind == "chat_message" {
		return Message{Title: title, Body: body, URL: fmt.Sprintf("/chat/%d", bookingID), Tag: fmt.Sprintf("chat-%d", bookingID)}
	}
	return Message{Title: title, Body: body, URL: fmt.Sprintf("/bookings/%d", bookingID), Tag: fmt.Sprintf("booking-%d", bookingID)}
}

func (s *Service) Subscribe(ctx context.Context, params SubscribeParams) error {
	if !isPushServiceEndpoint(params.Endpoint) {
		return errUnsupportedPushService()
	}
	err := s.repo.Upsert(ctx, NewSubscription{
		UserID:   params.UserID,
		Endpoint: params.Endpoint,
		P256dh:   params.P256dh,
		Auth:     params.Auth,
	})
	if err != nil {
		return errSubscribeFailed(err)
	}
	return nil
}

// Unsubscribe is idempotent and never reports whether the endpoint existed.
func (s *Service) Unsubscribe(ctx context.Context, userID int64, endpoint string) error {
	if err := s.repo.Delete(ctx, userID, endpoint); err != nil {
		return errUnsubscribeFailed(err)
	}
	return nil
}

// isPushServiceEndpoint guards against SSRF: the push worker POSTs to every
// stored endpoint, so only the browsers' real push services are accepted.
// shortcut: unknown browsers' push hosts are rejected, add a host when one shows up.
func isPushServiceEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Port() != "" {
		return false
	}
	switch host := u.Hostname(); host {
	case "fcm.googleapis.com", // Chrome, Opera, Brave, Samsung
		"updates.push.services.mozilla.com", // Firefox
		"web.push.apple.com":                // Safari
		return true
	default:
		return strings.HasSuffix(host, ".notify.windows.com") // Edge (WNS)
	}
}
