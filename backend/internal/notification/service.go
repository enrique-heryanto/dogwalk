package notification

import (
	"context"
	"log"
)

// Service is a placeholder until the notifications table and the realtime
// push exist: it only logs. It already satisfies booking.Notifier so wiring
// doesn't change later.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Notify(ctx context.Context, userID int64, kind, message string, bookingID int64) {
	log.Printf("notification (stub): user=%d type=%s booking=%d: %s", userID, kind, bookingID, message)
}
