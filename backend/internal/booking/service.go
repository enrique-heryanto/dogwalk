package booking

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"time"

	"dogwalk/pkg/apperr"
	"dogwalk/pkg/clock"
	"dogwalk/pkg/geo"
	"dogwalk/pkg/schedule"
)

const (
	// paymentWindow is how long a booked walker is held for the owner to pay.
	paymentWindow = 10 * time.Minute
	// acceptanceWindow is how long the walker has to answer a paid booking (ST04).
	acceptanceWindow = 20 * time.Minute
	// maxPickupDistanceKm is the farthest a walker can be from the pickup
	// point. Matchmaking must use the same radius, or it lists walkers this
	// rejects.
	maxPickupDistanceKm = 10.0

	bookingCodeLength   = 8
	bookingCodeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// bookingCodeAttempts bounds retries on a code collision. With 26^8
	// codes a single retry is already vanishingly rare.
	bookingCodeAttempts = 5
	startCodeDigits     = 6

	// expireBatchSize caps how many lapsed bookings one ExpirePending run
	// handles, keeping its transaction short.
	expireBatchSize = 100
)

// Party is which side of a booking the caller is on. It decides which
// bookings they can see: owners see every booking they made, walkers only
// those sent to them that were paid.
type Party int

const (
	PartyOwner Party = iota
	PartyWalker
)

type Repository interface {
	LockWalker(ctx context.Context, walkerID int64) (Walker, error)
	WalkerBusy(ctx context.Context, walkerID int64, slot Slot, now time.Time) (bool, error)
	DogBusy(ctx context.Context, dogID int64, slot Slot, now time.Time) (bool, error)
	Create(ctx context.Context, n NewBooking) (Booking, error)
	Get(ctx context.Context, p Party, userID, id int64) (Booking, error)
	GetForUpdate(ctx context.Context, p Party, userID, id int64) (Booking, error)
	List(ctx context.Context, p Party, userID int64) ([]Booking, error)
	UpdateState(ctx context.Context, b Booking) (time.Time, error)
	ExpireUnpaid(ctx context.Context, now time.Time) (int64, error)
	LockExpiredPending(ctx context.Context, now time.Time, limit int) ([]Booking, error)
}

// TxRunner runs fn in one transaction; repositories called with the ctx it
// passes to fn (this domain's and payment's) join that transaction.
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// PaymentProcessor charges and refunds a booking (payment). Both join the
// caller's transaction, so a failed state change rolls the payment back too.
type PaymentProcessor interface {
	Charge(ctx context.Context, bookingID int64, amount float64, method string, paidAt time.Time) error
	Refund(ctx context.Context, bookingID int64) error
}

// DogReader reports an owner's active dog's walk length (dog). It returns a
// not-found error for a dog that isn't theirs or was removed.
type DogReader interface {
	WalkDuration(ctx context.Context, ownerID, dogID int64) (int, error)
}

// ReviewGate blocks a user who owes a post-walk review (review, ST11/ST12).
type ReviewGate interface {
	HasPendingReview(ctx context.Context, userID int64) (bool, error)
}

// Notifier fires lifecycle notifications (notification, ST15). It's
// best-effort - a failed notification never undoes a committed transition -
// so it returns nothing.
type Notifier interface {
	Notify(ctx context.Context, userID int64, kind, message string, bookingID int64)
}

// Deps are the Service's collaborators, all wired by internal/app.
type Deps struct {
	Repo     Repository
	Tx       TxRunner
	Payments PaymentProcessor
	Dogs     DogReader
	Reviews  ReviewGate
	Notifier Notifier
	Clock    clock.Clock
}

type CreateParams struct {
	OwnerID      int64
	WalkerID     int64
	DogID        int64
	ScheduledAt  time.Time
	Address      string
	Latitude     float64
	Longitude    float64
	Instructions *string
}

type PayParams struct {
	OwnerID   int64
	BookingID int64
	Method    string
}

type Service struct {
	repo     Repository
	tx       TxRunner
	payments PaymentProcessor
	dogs     DogReader
	reviews  ReviewGate
	notifier Notifier
	clock    clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{
		repo:     d.Repo,
		tx:       d.Tx,
		payments: d.Payments,
		dogs:     d.Dogs,
		reviews:  d.Reviews,
		notifier: d.Notifier,
		clock:    d.Clock,
	}
}

// Create is the owner tapping "Book": it holds the walker's slot as an
// awaiting_payment booking for paymentWindow. The walker isn't told until
// the owner pays.
//
// Two layers keep a walker from being double-booked. The hold itself is the
// booking's status - any later booking of an overlapping slot finds it and
// gets walker_unavailable. LockWalker only covers the instant of creation:
// without it, two bookings arriving together could both find the slot free
// before either inserted.
func (s *Service) Create(ctx context.Context, p CreateParams) (Booking, error) {
	if err := schedule.Validate(s.clock.Now(), p.ScheduledAt); err != nil {
		return Booking{}, errInvalidSchedule(err)
	}

	if err := s.checkReviewGate(ctx, p.OwnerID); err != nil {
		return Booking{}, err
	}

	minutes, err := s.dogs.WalkDuration(ctx, p.OwnerID, p.DogID)
	if err != nil {
		return Booking{}, err
	}

	var created Booking
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		w, err := s.repo.LockWalker(ctx, p.WalkerID)
		if err != nil {
			if errors.Is(err, ErrWalkerNotFound) {
				return errWalkerNotFound()
			}
			return err
		}
		// A walker without a location or rate can't be matched or priced.
		// Matchmaking never lists one, so only a hand-made request gets here.
		if w.Latitude == nil || w.Longitude == nil || w.HourlyRate == nil {
			return errWalkerNotFound()
		}

		if geo.DistanceKm(*w.Latitude, *w.Longitude, p.Latitude, p.Longitude) > maxPickupDistanceKm {
			return errWalkerOutOfRange()
		}

		// Read after the lock: a booking that waited on it must see the
		// hold the one before it just committed.
		now := s.clock.Now()
		slot := Slot{Start: p.ScheduledAt, End: p.ScheduledAt.Add(time.Duration(minutes) * time.Minute)}

		busy, err := s.repo.WalkerBusy(ctx, w.ID, slot, now)
		if err != nil {
			return err
		}
		if busy {
			return errWalkerUnavailable()
		}

		busy, err = s.repo.DogBusy(ctx, p.DogID, slot, now)
		if err != nil {
			return err
		}
		if busy {
			return errDogAlreadyBooked()
		}

		n := NewBooking{
			OwnerID:           p.OwnerID,
			WalkerID:          w.ID,
			DogID:             p.DogID,
			Status:            StatusAwaitingPayment,
			ScheduledAt:       p.ScheduledAt,
			DurationMinutes:   minutes,
			Address:           p.Address,
			Latitude:          p.Latitude,
			Longitude:         p.Longitude,
			Instructions:      p.Instructions,
			TotalPrice:        price(*w.HourlyRate, minutes),
			RequestedAt:       now,
			PaymentDeadlineAt: now.Add(paymentWindow),
			IsLate:            false,
		}
		for range bookingCodeAttempts {
			if n.Code, err = randomString(bookingCodeAlphabet, bookingCodeLength); err != nil {
				return err
			}
			created, err = s.repo.Create(ctx, n)
			if !errors.Is(err, ErrCodeTaken) {
				return err
			}
		}
		return err
	})
	if err != nil {
		return Booking{}, resolve(err, "booking_create_failed", "could not create the booking")
	}

	return created, nil
}

// Pay takes the owner's payment and hands the booking to the walker, whose
// acceptance window starts now.
func (s *Service) Pay(ctx context.Context, p PayParams) (Booking, error) {
	var paid Booking
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, err := s.lockBooking(ctx, PartyOwner, p.OwnerID, p.BookingID)
		if err != nil {
			return err
		}
		if b.Status != StatusAwaitingPayment {
			return errBookingNotPayable()
		}

		now := s.clock.Now()
		if !now.Before(b.PaymentDeadlineAt) {
			return errPaymentWindowExpired()
		}

		if err := s.payments.Charge(ctx, b.ID, b.TotalPrice, p.Method, now); err != nil {
			return err
		}

		deadline := now.Add(acceptanceWindow)
		b.Status = StatusPending
		b.PaidAt = &now
		b.AcceptanceDeadlineAt = &deadline
		if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
			return err
		}

		paid = b
		return nil
	})
	if err != nil {
		return Booking{}, resolve(err, "booking_pay_failed", "could not pay for the booking")
	}

	s.notifier.Notify(ctx, paid.WalkerID, "booking_request",
		fmt.Sprintf("New walk request %s - respond within %d minutes", paid.Code, int(acceptanceWindow.Minutes())), paid.ID)

	return paid, nil
}

// Accept is the walker taking a paid booking, which confirms the walk and
// issues the start code the owner will hand over at pickup (ST06).
func (s *Service) Accept(ctx context.Context, walkerID, bookingID int64) (Booking, error) {
	if err := s.checkReviewGate(ctx, walkerID); err != nil {
		return Booking{}, err
	}

	var accepted Booking
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, now, err := s.lockAwaitingWalker(ctx, walkerID, bookingID)
		if err != nil {
			return err
		}

		startCode, err := randomString("0123456789", startCodeDigits)
		if err != nil {
			return err
		}

		b.Status = StatusConfirmed
		b.RespondedAt = &now
		b.StartCode = &startCode
		if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
			return err
		}

		accepted = b
		return nil
	})
	if err != nil {
		return Booking{}, resolve(err, "booking_accept_failed", "could not accept the booking")
	}

	s.notifier.Notify(ctx, accepted.OwnerID, "booking_accepted",
		fmt.Sprintf("Your walk %s was accepted", accepted.Code), accepted.ID)

	return accepted, nil
}

// Reject is the walker declining a paid booking; the owner is refunded.
func (s *Service) Reject(ctx context.Context, walkerID, bookingID int64) (Booking, error) {
	var rejected Booking
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, now, err := s.lockAwaitingWalker(ctx, walkerID, bookingID)
		if err != nil {
			return err
		}

		if err := s.payments.Refund(ctx, b.ID); err != nil {
			return err
		}

		b.Status = StatusRejected
		b.RespondedAt = &now
		if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
			return err
		}

		rejected = b
		return nil
	})
	if err != nil {
		return Booking{}, resolve(err, "booking_reject_failed", "could not reject the booking")
	}

	s.notifier.Notify(ctx, rejected.OwnerID, "booking_rejected",
		fmt.Sprintf("Your walk %s was declined and refunded", rejected.Code), rejected.ID)

	return rejected, nil
}

// Cancel is the owner withdrawing a booking before the walker answers. An
// unpaid one just releases the walker; a paid one is also refunded and the
// walker told. Cancelling a confirmed walk needs the ST05 cancellation
// policy (what gets refunded, how late) and isn't supported yet.
//
// Deadlines aren't checked: cancelling a booking whose window just lapsed
// ends it the same way the expiry sweep would, with the same refund.
func (s *Service) Cancel(ctx context.Context, ownerID, bookingID int64) (Booking, error) {
	var cancelled Booking
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, err := s.lockBooking(ctx, PartyOwner, ownerID, bookingID)
		if err != nil {
			return err
		}

		switch b.Status {
		case StatusAwaitingPayment:
		case StatusPending:
			if err := s.payments.Refund(ctx, b.ID); err != nil {
				return err
			}
		default:
			return errBookingNotCancellable()
		}

		now := s.clock.Now()
		b.Status = StatusCancelled
		b.CancelledAt = &now
		if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
			return err
		}

		cancelled = b
		return nil
	})
	if err != nil {
		return Booking{}, resolve(err, "booking_cancel_failed", "could not cancel the booking")
	}

	// The walker only ever knew about it if it had been paid.
	if cancelled.PaidAt != nil {
		s.notifier.Notify(ctx, cancelled.WalkerID, "booking_cancelled",
			fmt.Sprintf("Walk %s was cancelled by the owner", cancelled.Code), cancelled.ID)
	}

	return cancelled, nil
}

func (s *Service) Get(ctx context.Context, p Party, userID, bookingID int64) (Booking, error) {
	b, err := s.repo.Get(ctx, p, userID, bookingID)
	if err != nil {
		if errors.Is(err, ErrBookingNotFound) {
			return Booking{}, errBookingNotFound()
		}
		return Booking{}, apperr.Internal("booking_read_failed", "could not load the booking", err)
	}

	return b, nil
}

func (s *Service) List(ctx context.Context, p Party, userID int64) ([]Booking, error) {
	bookings, err := s.repo.List(ctx, p, userID)
	if err != nil {
		return nil, apperr.Internal("booking_list_failed", "could not load bookings", err)
	}

	return bookings, nil
}

// ExpireUnpaid ends every booking whose payment window lapsed (worker job).
// No payment row exists yet at that stage, so there's nothing to fail or
// refund, and the walker never knew about it, so nobody is notified.
func (s *Service) ExpireUnpaid(ctx context.Context) (int64, error) {
	n, err := s.repo.ExpireUnpaid(ctx, s.clock.Now())
	if err != nil {
		return 0, apperr.Internal("booking_expire_failed", "could not expire unpaid bookings", err)
	}

	return n, nil
}

// ExpirePending ends up to expireBatchSize paid bookings the walker didn't
// answer in time, refunding each (worker job, ST04). It returns how many it
// expired; the worker calls it again on its next tick for any remainder.
func (s *Service) ExpirePending(ctx context.Context) (int, error) {
	var expired []Booking
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		bookings, err := s.repo.LockExpiredPending(ctx, s.clock.Now(), expireBatchSize)
		if err != nil {
			return err
		}

		for _, b := range bookings {
			if err := s.payments.Refund(ctx, b.ID); err != nil {
				return err
			}

			b.Status = StatusExpired
			if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
				return err
			}
			expired = append(expired, b)
		}
		return nil
	})
	if err != nil {
		return 0, resolve(err, "booking_expire_failed", "could not expire pending bookings")
	}

	for _, b := range expired {
		s.notifier.Notify(ctx, b.OwnerID, "booking_expired",
			fmt.Sprintf("The walker didn't respond to %s in time; you've been refunded", b.Code), b.ID)
	}

	return len(expired), nil
}

func (s *Service) checkReviewGate(ctx context.Context, userID int64) error {
	pending, err := s.reviews.HasPendingReview(ctx, userID)
	if err != nil {
		return apperr.Internal("review_check_failed", "could not check pending reviews", err)
	}
	if pending {
		return errPendingReview()
	}

	return nil
}

// lockBooking row-locks the caller's booking for the rest of the transaction.
func (s *Service) lockBooking(ctx context.Context, p Party, userID, bookingID int64) (Booking, error) {
	b, err := s.repo.GetForUpdate(ctx, p, userID, bookingID)
	if err != nil {
		if errors.Is(err, ErrBookingNotFound) {
			return Booking{}, errBookingNotFound()
		}
		return Booking{}, err
	}

	return b, nil
}

// lockAwaitingWalker locks a booking the walker can still answer: pending,
// and inside its acceptance window. It also returns the time it checked the
// window at, for responded_at.
func (s *Service) lockAwaitingWalker(ctx context.Context, walkerID, bookingID int64) (Booking, time.Time, error) {
	b, err := s.lockBooking(ctx, PartyWalker, walkerID, bookingID)
	if err != nil {
		return Booking{}, time.Time{}, err
	}
	if b.Status != StatusPending {
		return Booking{}, time.Time{}, errBookingNotPending()
	}

	now := s.clock.Now()
	if b.AcceptanceDeadlineAt == nil || !now.Before(*b.AcceptanceDeadlineAt) {
		return Booking{}, time.Time{}, errAcceptanceWindowExpired()
	}

	return b, now, nil
}

// price is the walker's hourly rate prorated to the walk length, rounded to
// two decimal places.
func price(hourlyRate float64, minutes int) float64 {
	return math.Round(hourlyRate*float64(minutes)/60*100) / 100
}

// randomString draws n characters uniformly from alphabet using crypto/rand -
// the start code is a secret the walker proves possession of (ST06).
func randomString(alphabet string, n int) (string, error) {
	size := big.NewInt(int64(len(alphabet)))
	b := make([]byte, n)
	for i := range b {
		idx, err := rand.Int(rand.Reader, size)
		if err != nil {
			return "", err
		}
		b[i] = alphabet[idx.Int64()]
	}

	return string(b), nil
}
