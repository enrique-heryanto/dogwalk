package earning

import (
	"context"
	"fmt"

	"dogwalk/pkg/apperr"
)

// platformFeePercent is the platform's cut of everything a walker earns.
// Edit it to change the fee; each earning stores the fee it was charged, so
// past rows keep theirs.
const platformFeePercent = 10

type Repository interface {
	Create(ctx context.Context, n NewEarning) error
	ListByWalker(ctx context.Context, walkerID int64) ([]ListedEarning, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// RecordWalk records what a completed walk earned its walker. gross is the
// walk's price, in whole rupiah. Called inside booking's transaction.
func (s *Service) RecordWalk(ctx context.Context, walkerID, bookingID, gross int64) error {
	return s.record(ctx, walkerID, bookingID, KindWalk, gross)
}

// RecordLateCancellation records the walker's share of a walk the owner
// cancelled inside the late window: gross is what the platform kept (the
// price minus the owner's refund), in whole rupiah. Called inside booking's
// transaction.
func (s *Service) RecordLateCancellation(ctx context.Context, walkerID, bookingID, gross int64) error {
	return s.record(ctx, walkerID, bookingID, KindLateCancellation, gross)
}

func (s *Service) record(ctx context.Context, walkerID, bookingID int64, kind string, gross int64) error {
	if gross <= 0 {
		return apperr.Internal("earning_record_failed", "could not record the walker's earnings",
			fmt.Errorf("booking %d: %s earning of %d", bookingID, kind, gross))
	}

	fee := platformFee(gross)
	err := s.repo.Create(ctx, NewEarning{
		WalkerID:    walkerID,
		BookingID:   bookingID,
		Kind:        kind,
		GrossAmount: gross,
		FeeAmount:   fee,
		Amount:      gross - fee,
	})
	if err != nil {
		return apperr.Internal("earning_record_failed", "could not record the walker's earnings", err)
	}
	return nil
}

// platformFee is the platform's cut of gross. Integer math, rounded down, so
// any remainder goes to the walker: money is never a float.
func platformFee(gross int64) int64 {
	return gross * platformFeePercent / 100
}

// Summary is the walker's whole ledger and its total.
func (s *Service) Summary(ctx context.Context, walkerID int64) (Summary, error) {
	earnings, err := s.repo.ListByWalker(ctx, walkerID)
	if err != nil {
		return Summary{}, apperr.Internal("earnings_read_failed", "could not load your earnings", err)
	}

	var total int64
	for _, e := range earnings {
		total += e.Amount
	}
	return Summary{Total: total, Earnings: earnings}, nil
}
