package schedule

import (
	"errors"
	"time"
)

const (
	// SlotInterval is the scheduling grid: walks start on the hour or half hour.
	SlotInterval = 30 * time.Minute

	// MaxAdvance is how far ahead a walk can be booked.
	MaxAdvance = 7 * 24 * time.Hour

	// MinLead is the earliest a walk can start, measured from booking time. It
	// covers booking's payment window (30m) plus the walker's acceptance window
	// (20m), so a walk can never start before the walker had to answer.
	MinLead = 60 * time.Minute
)

var (
	ErrMisaligned  = errors.New("scheduled_at must be on a 30-minute boundary")
	ErrTooSoon     = errors.New("scheduled_at must be at least 60 minutes from now")
	ErrTooFarAhead = errors.New("scheduled_at must be within 7 days from now")
)

// Validate reports whether at is a bookable walk start, as seen at now.
func Validate(now, at time.Time) error {
	if !at.Equal(at.Truncate(SlotInterval)) {
		return ErrMisaligned
	}
	if at.Before(now.Add(MinLead)) {
		return ErrTooSoon
	}
	if at.After(now.Add(MaxAdvance)) {
		return ErrTooFarAhead
	}

	return nil
}
