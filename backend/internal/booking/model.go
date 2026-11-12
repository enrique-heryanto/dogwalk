package booking

import "time"

// Status values for bookings.status. One row carries a walk from the owner
// tapping "Book" to the walk ending:
//
//	awaiting_payment -> pending -> confirmed -> in_progress -> completed
//
// with the terminal exits payment_expired (unpaid in time), rejected (walker
// declined), expired (walker didn't answer in time) and cancelled.
const (
	StatusAwaitingPayment = "awaiting_payment"
	StatusPending         = "pending"
	StatusConfirmed       = "confirmed"
	StatusInProgress      = "in_progress"
	StatusCompleted       = "completed"
	StatusPaymentExpired  = "payment_expired"
	StatusRejected        = "rejected"
	StatusExpired         = "expired"
	StatusCancelled       = "cancelled"
)

// Booking is a bookings row. TotalPrice is in whole rupiah. Latitude and
// Longitude are nullable in the schema but always set by Create, which
// requires a pickup point. The walk-phase fields stay nil until the walker
// accepts (StartCode) or the walk starts.
type Booking struct {
	ID              int64     `db:"id"`
	Code            string    `db:"code"`
	OwnerID         int64     `db:"owner_id"`
	WalkerID        int64     `db:"walker_id"`
	DogID           int64     `db:"dog_id"`
	Status          string    `db:"status"`
	ScheduledAt     time.Time `db:"scheduled_at"`
	DurationMinutes int       `db:"duration_minutes"`
	Address         string    `db:"address"`
	Latitude        float64   `db:"latitude"`
	Longitude       float64   `db:"longitude"`
	Instructions    *string   `db:"instructions"`
	TotalPrice      int64     `db:"total_price"`

	RequestedAt          time.Time  `db:"requested_at"`
	PaymentDeadlineAt    time.Time  `db:"payment_deadline_at"`
	PaidAt               *time.Time `db:"paid_at"`
	AcceptanceDeadlineAt *time.Time `db:"acceptance_deadline_at"`
	RespondedAt          *time.Time `db:"responded_at"`

	StartCode *string `db:"start_code"`
	// OwnerMissingAt is when the walker, at pickup, reported the owner
	// missing (ReportOwnerMissing); nil if they didn't.
	OwnerMissingAt *time.Time `db:"owner_missing_at"`
	StartedAt      *time.Time `db:"started_at"`
	EndedAt        *time.Time `db:"ended_at"`
	// EndedBy is who completed the walk: sideWalker, or sideSystem when the
	// walker never ended it (AutoEnd). EndRemindedAt is when the walker was
	// reminded to end it (RemindUnended); nil until then.
	EndedBy       *string    `db:"ended_by"`
	EndRemindedAt *time.Time `db:"end_reminded_at"`
	// Set when the walker ends the walk (ST07). EndPhotoPath is relative to
	// UPLOAD_DIR; EarlyEndReason is only kept for a walk that ended early
	// (see endedEarly). Both stay nil on a walk the system ended.
	EndPhotoPath       *string    `db:"end_photo_path"`
	EarlyEndReason     *string    `db:"early_end_reason"`
	CancelledAt        *time.Time `db:"cancelled_at"`
	CancellationReason *string    `db:"cancellation_reason"`
	// Set on cancelling (ST05): which side cancelled (sidePetOwner,
	// sideWalker, or sideSystem for a no-show) and how much the owner got back in whole rupiah - nil when
	// nothing was paid. See cancellation.go.
	CancelledBy  *string `db:"cancelled_by"`
	RefundAmount *int64  `db:"refund_amount"`
	IsLate       bool    `db:"is_late"`

	// Set by review once that side has submitted its post-walk review; the
	// walker's covers both their owner review and their dog review.
	OwnerReviewedAt  *time.Time `db:"owner_reviewed_at"`
	WalkerReviewedAt *time.Time `db:"walker_reviewed_at"`

	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// PersonSummary is the owner or walker of a listed booking. AvatarPath is
// relative to UPLOAD_DIR and nil when no avatar is set.
type PersonSummary struct {
	ID         int64   `db:"id"`
	Name       string  `db:"name"`
	AvatarPath *string `db:"avatar_path"`
}

// DogSummary is the dog of a listed booking. A deleted dog is still listed:
// the booking is part of its walk history.
type DogSummary struct {
	ID         int64   `db:"id"`
	Name       string  `db:"name"`
	Breed      string  `db:"breed"`
	AvatarPath *string `db:"avatar_path"`
}

// ListedBooking is a booking in GET /bookings, with who and what it's for,
// so a list can be shown without a request per booking (a walker can't read
// the owner's dog, and there's no public user endpoint).
type ListedBooking struct {
	Booking
	Owner  PersonSummary `db:"owner"`
	Walker PersonSummary `db:"walker"`
	Dog    DogSummary    `db:"dog"`
}

// Cursor is a position in the past bookings list (latest walk first): the
// last row of a page. The id breaks ties between walks at the same time.
type Cursor struct {
	ScheduledAt time.Time
	ID          int64
}

type NewBooking struct {
	Code              string
	OwnerID           int64
	WalkerID          int64
	DogID             int64
	Status            string
	ScheduledAt       time.Time
	DurationMinutes   int
	Address           string
	Latitude          float64
	Longitude         float64
	Instructions      *string
	TotalPrice        int64
	RequestedAt       time.Time
	PaymentDeadlineAt time.Time
	IsLate            bool
}

// Walker is the slice of a walker's users and walker_profiles rows a booking
// needs. The location is nil for a walker who hasn't finished their profile.
// ServiceRadiusKm is how far from that location they'll pick a dog up.
type Walker struct {
	ID                int64    `db:"id"`
	Latitude          *float64 `db:"latitude"`
	Longitude         *float64 `db:"longitude"`
	ServiceRadiusKm   int      `db:"service_radius_km"`
	AcceptingBookings bool     `db:"accepting_bookings"`
}

// Slot is the time range a walk occupies, [Start, End).
type Slot struct {
	Start time.Time
	End   time.Time
}

// HoldCutoffs decide which unfinished bookings still hold their slot: a
// pending one while acceptance_deadline_at is after Pending, an unpaid one
// while payment_deadline_at is after Unpaid.
type HoldCutoffs struct {
	Pending time.Time
	Unpaid  time.Time
}
