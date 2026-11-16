package notification

import (
	"context"
	"log"
	"net/url"
	"strings"
)

type Repository interface {
	Upsert(ctx context.Context, s NewSubscription) error
	Delete(ctx context.Context, userID int64, endpoint string) error
}

type SubscribeParams struct {
	UserID   int64
	Endpoint string
	P256dh   string
	Auth     string
}

// Service stores Web Push subscriptions. Notify is still a stub that only
// logs; sending comes with the push worker. It already satisfies
// booking.Notifier so wiring doesn't change later.
type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Notify(ctx context.Context, userID int64, kind, message string, bookingID int64) {
	log.Printf("notification (stub): user=%d type=%s booking=%d: %s", userID, kind, bookingID, message)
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
