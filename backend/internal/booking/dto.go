package booking

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

// uploadURLPrefix must match the static mount in internal/app.
const uploadURLPrefix = "/uploads/"

// CreateBookingRequest is the body for POST /bookings: the owner tapping
// "Book" on a walker from the matchmaking list. Price, walk length and
// deadlines are never client-supplied - the server derives them.
type CreateBookingRequest struct {
	WalkerID     int64     `json:"walker_id" binding:"required,gt=0"`
	DogID        int64     `json:"dog_id" binding:"required,gt=0"`
	ScheduledAt  time.Time `json:"scheduled_at" binding:"required"`
	Address      string    `json:"address" binding:"required,max=500"`
	Latitude     *float64  `json:"latitude" binding:"required,min=-90,max=90"`
	Longitude    *float64  `json:"longitude" binding:"required,min=-180,max=180"`
	Instructions *string   `json:"instructions" binding:"omitempty,max=2000"`
}

// StartBookingRequest is the body for POST /bookings/:id/start: the code the
// owner handed the walker at pickup. len=6 must match startCodeDigits.
type StartBookingRequest struct {
	StartCode string `json:"start_code" binding:"required,len=6,numeric"`
}

// CancelBookingRequest is the optional body for POST /bookings/:id/cancel.
// The reason is optional for the owner and required for the walker (the
// service checks that, since it depends on which side the caller is).
type CancelBookingRequest struct {
	Reason *string `json:"reason" binding:"omitempty,max=500"`
}

// EndBookingRequest is the text part of POST /bookings/:id/end's multipart
// body; the photo arrives as the "photo" file part. The reason is required
// when the walk ended early (the service checks that, since it depends on
// started_at) and dropped otherwise. The json tag is what validation errors
// report the field as.
type EndBookingRequest struct {
	EarlyEndReason *string `form:"early_end_reason" json:"early_end_reason" binding:"omitempty,max=500"`
}

type BookingResponse struct {
	ID                   int64      `json:"id"`
	Code                 string     `json:"code"`
	Status               string     `json:"status"`
	OwnerID              int64      `json:"owner_id"`
	WalkerID             int64      `json:"walker_id"`
	DogID                int64      `json:"dog_id"`
	ScheduledAt          time.Time  `json:"scheduled_at"`
	DurationMinutes      int        `json:"duration_minutes"`
	Address              string     `json:"address"`
	Latitude             float64    `json:"latitude"`
	Longitude            float64    `json:"longitude"`
	Instructions         *string    `json:"instructions"`
	TotalPrice           int64      `json:"total_price"` // whole rupiah
	RequestedAt          time.Time  `json:"requested_at"`
	PaymentDeadlineAt    time.Time  `json:"payment_deadline_at"`
	PaidAt               *time.Time `json:"paid_at"`
	AcceptanceDeadlineAt *time.Time `json:"acceptance_deadline_at"`
	RespondedAt          *time.Time `json:"responded_at"`
	StartCode            *string    `json:"start_code"`
	// The walker's "I'm here, owner isn't" (timeouts.go). owner_missing_at is
	// when they reported it; owner_deadline_at is when the owner must have
	// handed over the start code by, while the walk is still confirmed (else
	// null). late_at is when an unreported confirmed walk becomes late, which
	// also closes reporting; null otherwise.
	OwnerMissingAt     *time.Time `json:"owner_missing_at"`
	OwnerDeadlineAt    *time.Time `json:"owner_deadline_at"`
	LateAt             *time.Time `json:"late_at"`
	StartedAt          *time.Time `json:"started_at"`
	EndedAt            *time.Time `json:"ended_at"`
	EndedBy            *string    `json:"ended_by"` // "walker" | "system" (the walker never ended it)
	EndPhotoURL        *string    `json:"end_photo_url"`
	EarlyEndReason     *string    `json:"early_end_reason"`
	EndedEarly         bool       `json:"ended_early"`
	CancelledAt        *time.Time `json:"cancelled_at"`
	CancellationReason *string    `json:"cancellation_reason"`
	CancelledBy        *string    `json:"cancelled_by"`  // "pet-owner" | "walker" | "system" (no-show)
	RefundAmount       *int64     `json:"refund_amount"` // whole rupiah back to the owner: on cancelling, or a late walk's penalty on completing (ST08)
	// The cancellation policy as it applies to this booking, for its owner
	// while they can still cancel a paid one (see cancellation.go); null
	// otherwise. Before free_cancellation_until the refund is total_price,
	// after it late_cancellation_refund. A pending or late (is_late) booking
	// is always free, so its free_cancellation_until is null.
	FreeCancellationUntil  *time.Time `json:"free_cancellation_until"`
	LateCancellationRefund *int64     `json:"late_cancellation_refund"`
	IsLate                 bool       `json:"is_late"`
	OwnerReviewedAt        *time.Time `json:"owner_reviewed_at"`
	WalkerReviewedAt       *time.Time `json:"walker_reviewed_at"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

// newBookingResponse maps a booking for one side of it. The start code is
// the owner's to hand over at pickup - the walker proves they have the dog by
// entering it (ST06) - so it's always null for the walker.
func newBookingResponse(b Booking, p Party) BookingResponse {
	res := BookingResponse{
		ID:                   b.ID,
		Code:                 b.Code,
		Status:               b.Status,
		OwnerID:              b.OwnerID,
		WalkerID:             b.WalkerID,
		DogID:                b.DogID,
		ScheduledAt:          b.ScheduledAt,
		DurationMinutes:      b.DurationMinutes,
		Address:              b.Address,
		Latitude:             b.Latitude,
		Longitude:            b.Longitude,
		Instructions:         b.Instructions,
		TotalPrice:           b.TotalPrice,
		RequestedAt:          b.RequestedAt,
		PaymentDeadlineAt:    b.PaymentDeadlineAt,
		PaidAt:               b.PaidAt,
		AcceptanceDeadlineAt: b.AcceptanceDeadlineAt,
		RespondedAt:          b.RespondedAt,
		OwnerMissingAt:       b.OwnerMissingAt,
		StartedAt:            b.StartedAt,
		EndedAt:              b.EndedAt,
		EndedBy:              b.EndedBy,
		EndPhotoURL:          uploadURL(b.EndPhotoPath),
		EarlyEndReason:       b.EarlyEndReason,
		EndedEarly:           endedEarly(b),
		CancelledAt:          b.CancelledAt,
		CancellationReason:   b.CancellationReason,
		CancelledBy:          b.CancelledBy,
		RefundAmount:         b.RefundAmount,
		IsLate:               b.IsLate,
		OwnerReviewedAt:      b.OwnerReviewedAt,
		WalkerReviewedAt:     b.WalkerReviewedAt,
		CreatedAt:            b.CreatedAt,
		UpdatedAt:            b.UpdatedAt,
	}

	if b.Status == StatusConfirmed {
		switch {
		case b.OwnerMissingAt != nil:
			deadline := ownerDeadline(b)
			res.OwnerDeadlineAt = &deadline
		case !b.IsLate:
			late := lateFrom(b)
			res.LateAt = &late
		}
	}

	if p == PartyOwner {
		res.StartCode = b.StartCode
		// A late walk cancels for a full refund (late.go), like a pending
		// one, so it gets no window.
		if b.Status == StatusConfirmed && !b.IsLate {
			until := freeCancellationUntil(b)
			late := lateCancellationRefund(b)
			res.FreeCancellationUntil = &until
			res.LateCancellationRefund = &late
		}
	}

	return res
}

// CreateBookingResponse is POST /bookings: the new booking and the checkout
// to send the owner to. CheckoutURL is null if the checkout couldn't be
// opened - the booking still holds the slot, and POST /bookings/:id/pay
// retries it.
type CreateBookingResponse struct {
	CheckoutURL *string         `json:"checkout_url"`
	Booking     BookingResponse `json:"booking"`
}

// PayResponse is POST /bookings/:id/pay: where to send the owner to pay. The
// booking is unchanged (still awaiting_payment) - it moves to pending once the
// provider confirms the payment.
type PayResponse struct {
	CheckoutURL string          `json:"checkout_url"`
	Booking     BookingResponse `json:"booking"`
}

type PersonSummaryResponse struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

type DogSummaryResponse struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Breed     string  `json:"breed"`
	AvatarURL *string `json:"avatar_url"`
}

// BookingListItemResponse is a booking in GET /bookings and the body of
// GET /bookings/:id: the booking object plus its owner, walker and dog.
type BookingListItemResponse struct {
	BookingResponse
	Owner  PersonSummaryResponse `json:"owner"`
	Walker PersonSummaryResponse `json:"walker"`
	Dog    DogSummaryResponse    `json:"dog"`
}

func uploadURL(path *string) *string {
	if path == nil || *path == "" {
		return nil
	}
	url := uploadURLPrefix + *path
	return &url
}

func newPersonSummaryResponse(s PersonSummary) PersonSummaryResponse {
	return PersonSummaryResponse{ID: s.ID, Name: s.Name, AvatarURL: uploadURL(s.AvatarPath)}
}

// partyOf is the caller's side of a booking they can see. A user can't book
// themselves, so they're never both.
func partyOf(b Booking, userID int64) Party {
	if b.OwnerID == userID {
		return PartyOwner
	}
	return PartyWalker
}

// newBookingListResponse maps the caller's bookings from both sides. Each one
// is shown from the caller's side of that booking (owner_id vs walker_id), so
// the start code only appears on the ones they own. It always returns a
// non-nil slice so an empty list is `"data": []`, not `"data": null`.
func newBookingListResponse(bookings []ListedBooking, userID int64) []BookingListItemResponse {
	res := make([]BookingListItemResponse, 0, len(bookings))
	for _, b := range bookings {
		res = append(res, newBookingListItemResponse(b, userID))
	}
	return res
}

// ListPastBookingsQuery is the query string of GET /bookings/past. Before is
// the next_cursor of the previous page, opaque to the client. The json tags
// only name the fields in validation errors.
type ListPastBookingsQuery struct {
	Limit  int    `form:"limit" json:"limit" binding:"omitempty,min=1,max=50"`
	Before string `form:"before" json:"before"`
}

// BookingPageResponse is one page of GET /bookings/past. Bookings is always
// non-nil; next_cursor is null on the last page.
type BookingPageResponse struct {
	Bookings   []BookingListItemResponse `json:"bookings"`
	NextCursor *string                   `json:"next_cursor"`
}

func newBookingPageResponse(p Page, userID int64) BookingPageResponse {
	res := BookingPageResponse{Bookings: newBookingListResponse(p.Bookings, userID)}
	if p.NextCursor != nil {
		next := encodeCursor(*p.NextCursor)
		res.NextCursor = &next
	}
	return res
}

// encodeCursor makes the opaque next_cursor: "<scheduled_at>|<id>" in
// URL-safe base64, so it can go into a query string as is. Nanosecond
// precision, so it compares exactly against the stored timestamp.
func encodeCursor(c Cursor) string {
	raw := c.ScheduledAt.UTC().Format(time.RFC3339Nano) + "|" + strconv.FormatInt(c.ID, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// decodeCursor reverses encodeCursor, rejecting anything it couldn't have
// made.
func decodeCursor(s string) (Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Cursor{}, err
	}
	at, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return Cursor{}, errors.New("cursor has no separator")
	}
	scheduledAt, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return Cursor{}, err
	}
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return Cursor{}, err
	}
	if n <= 0 {
		return Cursor{}, errors.New("cursor id must be positive")
	}
	return Cursor{ScheduledAt: scheduledAt, ID: n}, nil
}

// newBookingListItemResponse maps one booking, with its owner, walker and
// dog, from the caller's side of it (owner_id vs walker_id), so the start
// code only appears when they own it.
func newBookingListItemResponse(b ListedBooking, userID int64) BookingListItemResponse {
	return BookingListItemResponse{
		BookingResponse: newBookingResponse(b.Booking, partyOf(b.Booking, userID)),
		Owner:           newPersonSummaryResponse(b.Owner),
		Walker:          newPersonSummaryResponse(b.Walker),
		Dog: DogSummaryResponse{
			ID:        b.Dog.ID,
			Name:      b.Dog.Name,
			Breed:     b.Dog.Breed,
			AvatarURL: uploadURL(b.Dog.AvatarPath),
		},
	}
}
