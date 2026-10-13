package review

import "context"

// Service is a placeholder until the reviews table and endpoints exist. It
// already satisfies booking.ReviewGate so wiring doesn't change later.
type Service struct{}

func NewService() *Service {
	return &Service{}
}

// HasPendingReview reports whether userID has a completed booking they
// haven't reviewed yet. TODO: always false until reviews are implemented.
func (s *Service) HasPendingReview(ctx context.Context, userID int64) (bool, error) {
	return false, nil
}
