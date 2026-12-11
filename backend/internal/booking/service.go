package booking

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"math/big"
	"strings"
	"time"

	"dogwalk/pkg/apperr"
	"dogwalk/pkg/clock"
	"dogwalk/pkg/geo"
	"dogwalk/pkg/imageupload"
	"dogwalk/pkg/pagination"
	"dogwalk/pkg/rupiah"
	"dogwalk/pkg/schedule"
)

const (
	// walkPrice is what every walk costs, in whole rupiah. It's flat until
	// pricing (walker rate, walk length) is designed.
	walkPrice int64 = 50_000

	// paymentWindow is how long a booked walker is held for the owner to pay.
	// It matches the shortest Checkout Session lifetime Stripe accepts.
	paymentWindow = 30 * time.Minute
	// paymentConfirmGrace extends the hold past paymentWindow for payments
	// already made but not yet confirmed: the provider's webhook can arrive
	// a little after the owner paid at the last second. A payment confirmed
	// within it still counts; one after it is refunded. No new checkout can
	// be started during it.
	paymentConfirmGrace = 2 * time.Minute
	// maxWaitingBookings caps the bookings one owner may have waiting at once:
	// awaiting payment or awaiting the walker's answer. Each blocks a walker's
	// slot and costs provider calls, so without it one account could book
	// every nearby walker and never pay - or pay, then cancel the still-pending
	// bookings for a full refund. Confirmed walks don't count: the walker
	// chose to take those.
	maxWaitingBookings = 5
	// acceptanceWindow is how long the walker has to answer a paid booking (ST04).
	acceptanceWindow = 20 * time.Minute
	// startEarlyWindow is how long before scheduled_at the walker may start a
	// confirmed walk (ST06). There's no upper bound: a walk that never starts
	// is flagged late (late.go, ST08) and left to the owner to cancel (ST05).
	startEarlyWindow = 15 * time.Minute
	// earlyEndRatio flags a walk that ran under this share of its
	// duration_minutes as ended early (ST07). The walker may still end it -
	// the flag, their required reason and the end photo are what the owner
	// sees. It's derived on read (endedEarly), never stored, so changing it
	// re-labels past walks too.
	earlyEndRatio = 0.8
	// walkPhotoDir is the sub-directory of UPLOAD_DIR end-of-walk photos go to.
	walkPhotoDir = "walk-photos"
	// photoFormField is the multipart field the end photo arrives in; upload
	// error codes are prefixed with it (photo_required, photo_too_large, ...).
	photoFormField = "photo"
	// maxPickupDistanceKm caps the walker's own service_radius_km, the
	// distance that decides whether they can take a booking. It's the largest
	// radius a walker profile accepts (user's max=50), so it only bites on a
	// row saved before that rule. Matchmaking applies the same radius, or it
	// would list walkers this rejects.
	maxPickupDistanceKm = 50.0

	bookingCodeLength   = 8
	bookingCodeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// bookingCodeAttempts bounds retries on a code collision. With 26^8
	// codes a single retry is already vanishingly rare.
	bookingCodeAttempts = 5
	startCodeDigits     = 6
	// maxStartFailures is how many wrong start codes a booking takes before
	// /start refuses for good: 5 guesses at 10^6 codes. A walk that can't
	// start then ends like any other unstarted one (late, then no-show).
	maxStartFailures = 5

	// expireBatchSize caps how many lapsed bookings one expiry run handles;
	// the worker's next tick picks up any remainder.
	//
	// shortcut: the sweeps poll, so each handles at most 100 bookings a minute
	// however many workers run (they split the same oldest 100), and a booking
	// that keeps failing stays at the head of every batch. At scale, enqueue an
	// asynq task per deadline (ProcessAt, unique per booking) for per-task
	// retries and real horizontal scaling, and keep these sweeps on a slower
	// tick as the safety net for tasks lost between commit and enqueue.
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
	LockOwner(ctx context.Context, ownerID int64) error
	WaitingCount(ctx context.Context, ownerID int64, cutoffs HoldCutoffs) (int, error)
	LockWalker(ctx context.Context, walkerID int64) (Walker, error)
	LockDog(ctx context.Context, ownerID, dogID int64) (int, error)
	WalkerBusy(ctx context.Context, walkerID int64, slot Slot, cutoffs HoldCutoffs) (bool, error)
	BusyWalkers(ctx context.Context, walkerIDs []int64, slot Slot, cutoffs HoldCutoffs) ([]int64, error)
	DogBusy(ctx context.Context, dogID int64, slot Slot, cutoffs HoldCutoffs) (bool, error)
	Create(ctx context.Context, n NewBooking) (Booking, error)
	Get(ctx context.Context, userID, id int64) (ListedBooking, error)
	GetForUpdate(ctx context.Context, p Party, userID, id int64) (Booking, error)
	GetForUpdateByID(ctx context.Context, id int64) (Booking, error)
	GetForUpdateByIDSkipLocked(ctx context.Context, id int64) (Booking, error)
	ListActive(ctx context.Context, userID int64) ([]ListedBooking, error)
	ListPast(ctx context.Context, userID int64, before *pagination.TimeID, limit int) ([]ListedBooking, error)
	UpdateState(ctx context.Context, b Booking) (time.Time, error)
	ListLapsedUnpaid(ctx context.Context, cutoff time.Time, limit int) ([]int64, error)
	ListLapsedPending(ctx context.Context, cutoff time.Time, limit int) ([]int64, error)
	ListLate(ctx context.Context, cutoff time.Time, limit int) ([]int64, error)
	ListNoShows(ctx context.Context, cutoff time.Time, ownerWait time.Duration, limit int) ([]int64, error)
	ListUnreminded(ctx context.Context, cutoff time.Time, grace time.Duration, limit int) ([]int64, error)
	ListOverdueEnds(ctx context.Context, cutoff time.Time, factor, limit int) ([]int64, error)
}

// TxRunner runs fn in one transaction; repositories called with the ctx it
// passes to fn (this domain's and payment's) join that transaction.
type TxRunner interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// PaymentProcessor runs the booking's payment (payment). Every method joins
// the caller's transaction, so a failed state change rolls the payment row
// back too. Refund and CancelCheckout make no provider call: they queue one,
// which payment's worker job sends once the transaction commits.
type PaymentProcessor interface {
	// StartCheckout returns the hosted checkout URL to send the owner to,
	// reusing the booking's open checkout if it has one.
	StartCheckout(ctx context.Context, bookingID, amount int64) (string, error)
	// MarkPaid records a confirmed payment; false means it already was
	// (a repeated webhook).
	MarkPaid(ctx context.Context, paymentID int64, paidAt time.Time) (bool, error)
	// Refund queues amount (whole rupiah, at most what was paid) to go back.
	Refund(ctx context.Context, bookingID, amount int64, refundedAt time.Time) error
	// CancelCheckout queues closing the booking's open checkout so it can't be paid.
	CancelCheckout(ctx context.Context, bookingID int64) error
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

// Publisher pushes an event to one user's open tabs (internal/realtime), so
// a page on screen updates without a reload. Push notifications skip focused
// tabs, so this is how an open app hears about a change.
type Publisher interface {
	Publish(ctx context.Context, userID int64, typ string, data any) error
}

// eventChanged tells a booking's owner and walker it changed (status, a late
// flag, an owner reported missing); clients refetch it.
const eventChanged = "booking.changed"

// Earnings records what a walk paid its walker in the earnings ledger
// (earning). Both join the caller's transaction, so an earning is written
// with the transition that earned it. Amounts are the gross, whole rupiah;
// the platform fee and the late penalty's rate are earning's business.
type Earnings interface {
	// RecordWalk returns the penalty charged for a late walk (ST08), whole
	// rupiah, for the owner's refund; 0 if it wasn't late.
	RecordWalk(ctx context.Context, walkerID, bookingID, gross int64, late bool) (int64, error)
	RecordLateCancellation(ctx context.Context, walkerID, bookingID, gross int64) error
}

// PhotoStore keeps the end-of-walk photos (internal/platform/storage).
type PhotoStore interface {
	Save(ctx context.Context, relPath string, r io.Reader) error
	Delete(ctx context.Context, relPath string) error
}

// Deps are the Service's collaborators, all wired by internal/app.
type Deps struct {
	Repo      Repository
	Tx        TxRunner
	Payments  PaymentProcessor
	Reviews   ReviewGate
	Notifier  Notifier
	Publisher Publisher
	Photos    PhotoStore
	Earnings  Earnings
	Clock     clock.Clock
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

type Service struct {
	repo      Repository
	tx        TxRunner
	payments  PaymentProcessor
	reviews   ReviewGate
	notifier  Notifier
	publisher Publisher
	photos    PhotoStore
	earnings  Earnings
	clock     clock.Clock
}

func NewService(d Deps) *Service {
	return &Service{
		repo:      d.Repo,
		tx:        d.Tx,
		payments:  d.Payments,
		reviews:   d.Reviews,
		notifier:  d.Notifier,
		publisher: d.Publisher,
		photos:    d.Photos,
		earnings:  d.Earnings,
		clock:     d.Clock,
	}
}

// Create is the owner tapping "Book": it holds the walker's slot as an
// awaiting_payment booking for paymentWindow and opens its checkout, returning
// the checkout URL. The walker isn't told until the owner pays.
//
// The checkout is opened after the booking commits, in its own transaction
// (Pay), so the walker lock is never held across provider calls. If that
// fails, the booking still stands and the URL is "": the slot is held, and
// the owner gets a checkout by calling Pay.
//
// Two layers keep a walker from being double-booked. The hold itself is the
// booking's status - any later booking of an overlapping slot finds it and
// gets walker_unavailable. LockWalker only covers the instant of creation:
// without it, two bookings arriving together could both find the slot free
// before either inserted. LockDog does the same for the dog, so one dog
// can't be booked with two walkers at once. LockOwner, taken first, does
// the same for the owner's maxWaitingBookings count.
func (s *Service) Create(ctx context.Context, p CreateParams) (Booking, string, error) {
	// Any account can be both owner and walker, so a user with a walker
	// profile could otherwise book themselves.
	if p.WalkerID == p.OwnerID {
		return Booking{}, "", errSelfBooking()
	}

	if err := schedule.Validate(s.clock.Now(), p.ScheduledAt); err != nil {
		return Booking{}, "", errInvalidSchedule(err)
	}

	if err := s.checkReviewGate(ctx, p.OwnerID); err != nil {
		return Booking{}, "", err
	}

	var created Booking
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		// Lock before counting: parallel requests for different walkers
		// would otherwise all count the same waiting bookings and all pass.
		if err := s.repo.LockOwner(ctx, p.OwnerID); err != nil {
			return err
		}
		waiting, err := s.repo.WaitingCount(ctx, p.OwnerID, holdCutoffs(s.clock.Now()))
		if err != nil {
			return err
		}
		if waiting >= maxWaitingBookings {
			return errTooManyWaitingBookings()
		}

		w, err := s.repo.LockWalker(ctx, p.WalkerID)
		if err != nil {
			if errors.Is(err, ErrWalkerNotFound) {
				return errWalkerNotFound()
			}
			return err
		}
		// A walker without a location can't be matched. Matchmaking never
		// lists one, so only a hand-made request gets here.
		if w.Latitude == nil || w.Longitude == nil {
			return errWalkerNotFound()
		}
		if !w.AcceptingBookings {
			return errWalkerNotAcceptingBookings()
		}

		maxKm := min(float64(w.ServiceRadiusKm), maxPickupDistanceKm)
		if geo.DistanceKm(*w.Latitude, *w.Longitude, p.Latitude, p.Longitude) > maxKm {
			return errWalkerOutOfRange()
		}

		minutes, err := s.repo.LockDog(ctx, p.OwnerID, p.DogID)
		if err != nil {
			if errors.Is(err, ErrDogNotFound) {
				return errDogNotFound()
			}
			return err
		}

		// Read after the lock: a booking that waited on it must see the
		// hold the one before it just committed.
		now := s.clock.Now()
		slot := Slot{Start: p.ScheduledAt, End: p.ScheduledAt.Add(time.Duration(minutes) * time.Minute)}
		cutoffs := holdCutoffs(now)

		busy, err := s.repo.WalkerBusy(ctx, w.ID, slot, cutoffs)
		if err != nil {
			return err
		}
		if busy {
			return errWalkerUnavailable()
		}

		busy, err = s.repo.DogBusy(ctx, p.DogID, slot, cutoffs)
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
			TotalPrice:        walkPrice,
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
		return Booking{}, "", resolve(err, "booking_create_failed", "could not create the booking")
	}

	_, url, err := s.Pay(ctx, p.OwnerID, created.ID)
	if err != nil {
		// Pay's error is client-facing; log what's underneath it.
		cause := err
		if inner := errors.Unwrap(err); inner != nil {
			cause = inner
		}
		log.Printf("booking %d: created, but opening its checkout failed: %v", created.ID, cause)
		return created, "", nil
	}

	return created, url, nil
}

// Pay returns the hosted checkout URL for the owner's unpaid booking. It
// doesn't change the booking: the provider's webhook (ConfirmPayment) does,
// once the payment actually goes through. Calling it again returns the same
// checkout while it's open, which is how "continue payment" works after the
// owner leaves the payment page.
//
// The booking's row lock is held across the provider call, so two Pay calls
// for one booking can't open two checkouts.
func (s *Service) Pay(ctx context.Context, ownerID, bookingID int64) (Booking, string, error) {
	var (
		b   Booking
		url string
	)
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		if b, err = s.lockBooking(ctx, PartyOwner, ownerID, bookingID); err != nil {
			return err
		}
		if b.Status != StatusAwaitingPayment {
			return errBookingNotPayable()
		}
		if !s.clock.Now().Before(b.PaymentDeadlineAt) {
			return errPaymentWindowExpired()
		}

		url, err = s.payments.StartCheckout(ctx, b.ID, b.TotalPrice)
		return err
	})
	if err != nil {
		return Booking{}, "", resolve(err, "booking_pay_failed", "could not start the payment")
	}

	return b, url, nil
}

// ConfirmPayment applies a payment the provider confirmed (payment webhook).
// If the booking is still waiting for it, the booking moves to pending and
// the walker is told; otherwise - the owner cancelled, or the payment came
// after the hold and its grace period ran out - the payment is refunded.
// A repeated webhook for the same payment is a no-op.
//
// The booking is locked before the payment row, the same order Pay and
// Cancel use, so these can't deadlock against each other.
func (s *Service) ConfirmPayment(ctx context.Context, bookingID, paymentID int64) error {
	var (
		b        Booking
		accepted bool
		refunded bool
	)
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		var err error
		if b, err = s.repo.GetForUpdateByID(ctx, bookingID); err != nil {
			return err
		}

		now := s.clock.Now()
		changed, err := s.payments.MarkPaid(ctx, paymentID, now)
		if err != nil || !changed {
			return err
		}

		if b.Status == StatusAwaitingPayment && now.Before(b.PaymentDeadlineAt.Add(paymentConfirmGrace)) {
			deadline := now.Add(acceptanceWindow)
			b.Status = StatusPending
			b.PaidAt = &now
			b.AcceptanceDeadlineAt = &deadline
			if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
				return err
			}
			accepted = true
			return nil
		}

		if err := s.payments.Refund(ctx, b.ID, b.TotalPrice, now); err != nil {
			return err
		}
		b.RefundAmount = &b.TotalPrice
		if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
			return err
		}
		refunded = true
		return nil
	})
	if err != nil {
		return resolve(err, "payment_confirm_failed", "could not confirm the payment")
	}

	switch {
	case accepted:
		s.publishChange(ctx, b)
		s.notifier.Notify(ctx, b.WalkerID, "booking_request",
			fmt.Sprintf("New walk request %s - respond within %d minutes", b.Code, int(acceptanceWindow.Minutes())), b.ID)
	case refunded:
		log.Printf("booking %d: payment %d arrived while %s; refunded", b.ID, paymentID, b.Status)
		s.notifier.Notify(ctx, b.OwnerID, "payment_late_refunded",
			fmt.Sprintf("Your payment for %s arrived after the booking was closed and has been refunded", b.Code), b.ID)
	}

	return nil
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

	s.publishChange(ctx, accepted)
	s.notifier.Notify(ctx, accepted.OwnerID, "booking_accepted",
		fmt.Sprintf("Your walk %s was accepted", accepted.Code), accepted.ID)

	return accepted, nil
}

type StartParams struct {
	WalkerID  int64
	BookingID int64
	StartCode string
}

// Start is the walker picking the dog up: they enter the start code the
// owner hands over (ST06), proving they have the dog, and the walk moves to
// in_progress. It opens startEarlyWindow before scheduled_at and closes when
// the slot ends, or at the owner's deadline if the walker reported them
// missing (startClosesAt, timeouts.go) - from then the walk is a no-show,
// whether or not CancelNoShows has got to it yet. A walk started late is
// flagged is_late here if MarkLate hasn't yet (late.go).
//
// A wrong code is counted and committed (only the booking's own walker can
// try at all); after maxStartFailures of them the walk can't be started.
func (s *Service) Start(ctx context.Context, p StartParams) (Booking, error) {
	var (
		started Booking
		wrong   bool
	)
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, err := s.lockBooking(ctx, PartyWalker, p.WalkerID, p.BookingID)
		if err != nil {
			return err
		}
		if b.Status != StatusConfirmed {
			return errBookingNotStartable()
		}

		now := s.clock.Now()
		if now.Before(b.ScheduledAt.Add(-startEarlyWindow)) {
			return errTooEarlyToStart()
		}
		if !now.Before(startClosesAt(b)) {
			return errStartWindowClosed()
		}

		// Constant time, so response timing doesn't leak how much of the
		// code matched.
		if b.StartFailures >= maxStartFailures {
			return errStartCodeLocked()
		}
		if b.StartCode == nil || subtle.ConstantTimeCompare([]byte(*b.StartCode), []byte(p.StartCode)) != 1 {
			// Commit the count: returning the error here would roll it back.
			b.StartFailures++
			_, err := s.repo.UpdateState(ctx, b)
			wrong = true
			return err
		}

		b.IsLate = isLate(b, now)
		b.Status = StatusInProgress
		b.StartedAt = &now
		if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
			return err
		}

		started = b
		return nil
	})
	if err != nil {
		return Booking{}, resolve(err, "booking_start_failed", "could not start the walk")
	}
	if wrong {
		return Booking{}, errInvalidStartCode()
	}

	s.publishChange(ctx, started)
	s.notifier.Notify(ctx, started.OwnerID, "walk_started",
		fmt.Sprintf("Walk %s has started", started.Code), started.ID)

	return started, nil
}

// ReportOwnerMissing is the walker at pickup tapping "I'm here, owner
// isn't" (ST08, timeouts.go): from scheduled_at until the walk would be late.
// The walk can't be late from then on, and the owner is told to hand over the
// start code by ownerDeadline, or the walk is cancelled with a full refund
// (CancelNoShows); the walker earns nothing for it. Reporting twice changes nothing.
func (s *Service) ReportOwnerMissing(ctx context.Context, walkerID, bookingID int64) (Booking, error) {
	var (
		reported Booking
		changed  bool
	)
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, err := s.lockBooking(ctx, PartyWalker, walkerID, bookingID)
		if err != nil {
			return err
		}
		if b.Status != StatusConfirmed {
			return errBookingNotStartable()
		}
		reported = b
		if b.OwnerMissingAt != nil {
			return nil
		}

		now := s.clock.Now()
		if now.Before(b.ScheduledAt) {
			return errTooEarlyToReport()
		}
		// By now the walker is the late one.
		if isLate(b, now) {
			return errReportWindowClosed()
		}

		b.OwnerMissingAt = &now
		if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
			return err
		}
		reported, changed = b, true
		return nil
	})
	if err != nil {
		return Booking{}, resolve(err, "owner_missing_report_failed", "could not report the owner missing")
	}

	if changed {
		s.publishChange(ctx, reported)
		minutes := int(math.Ceil(ownerDeadline(reported).Sub(*reported.OwnerMissingAt).Minutes()))
		s.notifier.Notify(ctx, reported.OwnerID, "owner_missing",
			fmt.Sprintf("Your walker is at pickup for %s. Hand over the start code within %d minutes, or the walk is cancelled and refunded",
				reported.Code, minutes), reported.ID)
	}

	return reported, nil
}

type EndParams struct {
	WalkerID       int64
	BookingID      int64
	Photo          io.Reader
	EarlyEndReason *string
}

// End is the walker finishing a walk (ST07): it moves to completed with the
// photo they took at the end. There's no minimum length and no owner
// approval - a walk that ran short is flagged instead (endedEarly), and then
// the walker must say why (early_end_reason_required). A full-length walk
// needs no reason; one sent anyway is dropped.
//
// A late walk (is_late, ST08) costs the walker a share of their earning,
// refunded to the owner in the same transaction (refund_amount).
//
// The photo is checked before anything else, and only written once the
// booking is known to be endable (status, reason), so a refused end never
// leaves a file behind. If the transaction fails after the write, the file
// is deleted.
func (s *Service) End(ctx context.Context, p EndParams) (Booking, error) {
	relPath, photo, err := imageupload.Prepare(p.Photo, walkPhotoDir)
	if err != nil {
		return Booking{}, imageupload.ResolveError(photoFormField, err)
	}

	saved := false
	var ended Booking
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, err := s.lockBooking(ctx, PartyWalker, p.WalkerID, p.BookingID)
		if err != nil {
			return err
		}
		if b.Status != StatusInProgress {
			return errBookingNotEndable()
		}

		now := s.clock.Now()
		b.EndedAt = &now
		b.EarlyEndReason = nil
		if endedEarly(b) {
			reason := ""
			if p.EarlyEndReason != nil {
				reason = strings.TrimSpace(*p.EarlyEndReason)
			}
			if reason == "" {
				return errEarlyEndReasonRequired()
			}
			b.EarlyEndReason = &reason
		}

		if err := s.photos.Save(ctx, relPath, photo); err != nil {
			return apperr.Internal("photo_store_failed", "could not save the photo", err)
		}
		saved = true
		b.EndPhotoPath = &relPath

		if err := s.complete(ctx, &b, now, sideWalker); err != nil {
			return err
		}

		ended = b
		return nil
	})
	if err != nil {
		if saved {
			if delErr := s.photos.Delete(ctx, relPath); delErr != nil {
				log.Printf("walk photo cleanup failed for %q: %v", relPath, delErr)
			}
		}
		return Booking{}, resolve(err, "booking_end_failed", "could not end the walk")
	}

	s.publishChange(ctx, ended)
	msg := fmt.Sprintf("Walk %s is done", ended.Code)
	if endedEarly(ended) {
		msg = fmt.Sprintf("Walk %s ended early (%d of %d min)", ended.Code, walkedMinutes(ended), ended.DurationMinutes)
	}
	s.notifier.Notify(ctx, ended.OwnerID, "walk_completed", msg+lateRefundNote(ended), ended.ID)

	return ended, nil
}

// complete moves a walk in progress to completed, ended by endedBy at now,
// and pays the walker, all in the caller's transaction. b.EndedAt and the
// end photo/reason are the caller's; complete sets the rest. A walk ended
// early still pays in full: the photo and reason are the owner's say. A late
// one doesn't: its penalty goes back to the owner, who waited.
func (s *Service) complete(ctx context.Context, b *Booking, now time.Time, endedBy string) error {
	b.Status = StatusCompleted
	b.EndedBy = &endedBy

	penalty, err := s.earnings.RecordWalk(ctx, b.WalkerID, b.ID, b.TotalPrice, b.IsLate)
	if err != nil {
		return err
	}
	if penalty > 0 {
		if err := s.payments.Refund(ctx, b.ID, penalty, now); err != nil {
			return err
		}
		b.RefundAmount = &penalty
	}

	b.UpdatedAt, err = s.repo.UpdateState(ctx, *b)
	return err
}

// lateRefundNote is the owner's notification suffix for a completed walk
// whose late penalty was refunded to them; "" otherwise.
func lateRefundNote(b Booking) string {
	if b.RefundAmount == nil {
		return ""
	}
	return fmt.Sprintf(". The walker was late, so %s has been refunded to you", rupiah.Format(*b.RefundAmount))
}

// walkedMinutes is how long a finished walk ran, in whole minutes (rounded
// down); 0 until it has both started and ended.
func walkedMinutes(b Booking) int {
	if b.StartedAt == nil || b.EndedAt == nil {
		return 0
	}
	return int(b.EndedAt.Sub(*b.StartedAt) / time.Minute)
}

// endedEarly reports whether a finished walk ran under earlyEndRatio of its
// duration_minutes. False until it has ended.
func endedEarly(b Booking) bool {
	if b.StartedAt == nil || b.EndedAt == nil {
		return false
	}
	planned := time.Duration(float64(b.DurationMinutes) * earlyEndRatio * float64(time.Minute))
	return b.EndedAt.Sub(*b.StartedAt) < planned
}

// Reject is the walker declining a paid booking; the owner is refunded.
func (s *Service) Reject(ctx context.Context, walkerID, bookingID int64) (Booking, error) {
	var rejected Booking
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, now, err := s.lockAwaitingWalker(ctx, walkerID, bookingID)
		if err != nil {
			return err
		}

		if err := s.payments.Refund(ctx, b.ID, b.TotalPrice, now); err != nil {
			return err
		}

		b.Status = StatusRejected
		b.RespondedAt = &now
		b.RefundAmount = &b.TotalPrice
		if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
			return err
		}

		rejected = b
		return nil
	})
	if err != nil {
		return Booking{}, resolve(err, "booking_reject_failed", "could not reject the booking")
	}

	s.publishChange(ctx, rejected)
	s.notifier.Notify(ctx, rejected.OwnerID, "booking_rejected",
		fmt.Sprintf("Your walk %s was declined and refunded", rejected.Code), rejected.ID)

	return rejected, nil
}

type CancelParams struct {
	UserID    int64
	BookingID int64
	Reason    *string
}

// Cancel is either side calling off a walk before it starts, under the policy
// in cancellation.go. Which side the caller is comes from the booking's
// owner_id / walker_id, never a role.
//
//   - Owner: an unpaid booking releases the walker and closes its checkout;
//     a pending one is refunded in full; a confirmed one in full until the
//     late-cancel window, partly inside it, and in full again once the walk
//     is late (late.go, ST08). The reason is optional.
//   - Walker: only a confirmed walk (a pending one is rejected instead), with
//     a reason (cancellation_reason_required otherwise); the owner is
//     refunded in full.
//
// Deadlines aren't checked: an owner cancelling a booking whose payment or
// acceptance window just lapsed ends it the same way the expiry sweep would,
// with the same refund.
func (s *Service) Cancel(ctx context.Context, p CancelParams) (Booking, error) {
	reason := trimmedOrNil(p.Reason)

	var cancelled Booking
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		b, err := s.repo.GetForUpdateByID(ctx, p.BookingID)
		if err != nil {
			if errors.Is(err, ErrBookingNotFound) {
				return errBookingNotFound()
			}
			return err
		}

		now := s.clock.Now()
		var refund *int64
		switch {
		case b.OwnerID == p.UserID:
			switch b.Status {
			case StatusAwaitingPayment:
				if err := s.payments.CancelCheckout(ctx, b.ID); err != nil {
					return err
				}
			case StatusPending, StatusConfirmed:
				b.IsLate = isLate(b, now)
				amount := ownerRefund(b, now)
				if err := s.payments.Refund(ctx, b.ID, amount, now); err != nil {
					return err
				}
				refund = &amount
			default:
				return errBookingNotCancellable()
			}
			b.CancelledBy = new(sidePetOwner)

		// A walker only sees a booking once it's paid (partyFilter).
		case b.WalkerID == p.UserID && b.PaidAt != nil:
			if b.Status != StatusConfirmed {
				return errBookingNotCancellable()
			}
			if reason == nil {
				return errCancellationReasonRequired()
			}
			amount := b.TotalPrice
			if err := s.payments.Refund(ctx, b.ID, amount, now); err != nil {
				return err
			}
			refund = &amount
			b.CancelledBy = new(sideWalker)

		default:
			return errBookingNotFound()
		}

		b.Status = StatusCancelled
		b.CancelledAt = &now
		b.CancellationReason = reason
		// Keep a refund already recorded: a payment confirmed after the hold
		// lapsed is refunded while the booking is still awaiting_payment.
		if refund != nil {
			b.RefundAmount = refund
		}
		if b.UpdatedAt, err = s.repo.UpdateState(ctx, b); err != nil {
			return err
		}
		// What the owner didn't get back of a late cancellation goes to the
		// walker who held the slot (less the platform fee).
		if refund != nil && *refund < b.TotalPrice {
			if err := s.earnings.RecordLateCancellation(ctx, b.WalkerID, b.ID, b.TotalPrice-*refund); err != nil {
				return err
			}
		}

		cancelled = b
		return nil
	})
	if err != nil {
		return Booking{}, resolve(err, "booking_cancel_failed", "could not cancel the booking")
	}

	// An unpaid booking is the owner's alone, and they cancelled it here.
	if cancelled.PaidAt != nil {
		s.publishChange(ctx, cancelled)
	}
	switch {
	case *cancelled.CancelledBy == sideWalker:
		s.notifier.Notify(ctx, cancelled.OwnerID, "booking_cancelled",
			fmt.Sprintf("The walker cancelled walk %s: %s. You've been refunded in full.",
				cancelled.Code, *cancelled.CancellationReason), cancelled.ID)
	// The walker only ever knew about it if it had been paid.
	case cancelled.PaidAt != nil:
		msg := fmt.Sprintf("Walk %s was cancelled by the owner", cancelled.Code)
		if cancelled.CancellationReason != nil {
			msg += ": " + *cancelled.CancellationReason
		}
		s.notifier.Notify(ctx, cancelled.WalkerID, "booking_cancelled", msg, cancelled.ID)
	}

	return cancelled, nil
}

// trimmedOrNil trims s, treating a missing or blank string as not given.
func trimmedOrNil(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func (s *Service) Get(ctx context.Context, userID, bookingID int64) (ListedBooking, error) {
	b, err := s.repo.Get(ctx, userID, bookingID)
	if err != nil {
		if errors.Is(err, ErrBookingNotFound) {
			return ListedBooking{}, errBookingNotFound()
		}
		return ListedBooking{}, apperr.Internal("booking_read_failed", "could not load the booking", err)
	}

	return b, nil
}

// ListActive is every booking still needing the caller, from both sides:
// not finished yet, or finished but not yet reviewed by them.
func (s *Service) ListActive(ctx context.Context, userID int64) ([]ListedBooking, error) {
	bookings, err := s.repo.ListActive(ctx, userID)
	if err != nil {
		return nil, apperr.Internal("booking_list_failed", "could not load bookings", err)
	}

	return bookings, nil
}

// ListPastParams is one page of the caller's past bookings. Before is the
// previous page's NextCursor; nil starts from the latest walk. Limit 0
// means pagination.DefaultLimit.
type ListPastParams struct {
	UserID int64
	Before *pagination.TimeID
	Limit  int
}

// Page is one page of past bookings. NextCursor is nil on the last page.
type Page struct {
	Bookings   []ListedBooking
	NextCursor *pagination.TimeID
}

// ListPast is one page of the caller's bookings that are no longer active
// (see ListActive), from both sides, latest walk first.
func (s *Service) ListPast(ctx context.Context, p ListPastParams) (Page, error) {
	limit := pagination.Limit(p.Limit)
	bookings, err := s.repo.ListPast(ctx, p.UserID, p.Before, limit+1)
	if err != nil {
		return Page{}, apperr.Internal("booking_list_failed", "could not load bookings", err)
	}

	bookings, next := pagination.Trim(bookings, limit, func(b ListedBooking) pagination.TimeID {
		return pagination.TimeID{At: b.ScheduledAt, ID: b.ID}
	})
	return Page{Bookings: bookings, NextCursor: next}, nil
}

// ExpireUnpaid ends up to expireBatchSize bookings whose payment window and
// grace period both lapsed (worker job): their checkout is closed so it can
// no longer be paid, and they move to payment_expired. The walker never
// knew about them, so nobody is notified.
//
// Each booking gets its own transaction, so one that fails (say, the
// provider is down) is retried on the next run without holding back the
// rest. It returns how many it expired and every failure, joined.
func (s *Service) ExpireUnpaid(ctx context.Context) (int, error) {
	ids, err := s.repo.ListLapsedUnpaid(ctx, s.clock.Now().Add(-paymentConfirmGrace), expireBatchSize)
	if err != nil {
		return 0, apperr.Internal("booking_expire_failed", "could not list unpaid bookings", err)
	}

	var (
		expired int
		errs    []error
	)
	for _, id := range ids {
		err := s.tx.WithTx(ctx, func(ctx context.Context) error {
			b, err := s.repo.GetForUpdateByIDSkipLocked(ctx, id)
			if err != nil {
				// Another worker has it; it handles the booking.
				if errors.Is(err, ErrBookingNotFound) {
					return nil
				}
				return err
			}
			// Paid or cancelled since it was listed.
			if b.Status != StatusAwaitingPayment {
				return nil
			}

			if err := s.payments.CancelCheckout(ctx, b.ID); err != nil {
				return err
			}

			b.Status = StatusPaymentExpired
			if _, err := s.repo.UpdateState(ctx, b); err != nil {
				return err
			}
			expired++
			return nil
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("booking %d: %w", id, err))
		}
	}

	return expired, errors.Join(errs...)
}

// ExpirePending ends up to expireBatchSize paid bookings the walker didn't
// answer in time, refunding each and telling the owner (worker job, ST04).
// Like ExpireUnpaid, each booking gets its own transaction.
func (s *Service) ExpirePending(ctx context.Context) (int, error) {
	ids, err := s.repo.ListLapsedPending(ctx, s.clock.Now(), expireBatchSize)
	if err != nil {
		return 0, apperr.Internal("booking_expire_failed", "could not list pending bookings", err)
	}

	var (
		expired int
		errs    []error
	)
	for _, id := range ids {
		var b Booking
		done := false
		err := s.tx.WithTx(ctx, func(ctx context.Context) error {
			var err error
			if b, err = s.repo.GetForUpdateByIDSkipLocked(ctx, id); err != nil {
				// Another worker has it; it handles the booking.
				if errors.Is(err, ErrBookingNotFound) {
					return nil
				}
				return err
			}
			// Answered since it was listed.
			if b.Status != StatusPending {
				return nil
			}

			now := s.clock.Now()
			if err := s.payments.Refund(ctx, b.ID, b.TotalPrice, now); err != nil {
				return err
			}

			b.Status = StatusExpired
			b.RefundAmount = &b.TotalPrice
			if _, err := s.repo.UpdateState(ctx, b); err != nil {
				return err
			}
			done = true
			return nil
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("booking %d: %w", id, err))
			continue
		}
		if done {
			expired++
			s.publishChange(ctx, b)
			s.notifier.Notify(ctx, b.OwnerID, "booking_expired",
				fmt.Sprintf("The walker didn't respond to %s in time; you've been refunded", b.Code), b.ID)
		}
	}

	return expired, errors.Join(errs...)
}

// MarkLate flags up to expireBatchSize confirmed walks the walker hasn't
// started by lateAfter past scheduled_at (worker job, ST08), and tells both
// sides: the owner may now cancel for a full refund or keep waiting. Like
// ExpirePending, each booking gets its own transaction.
func (s *Service) MarkLate(ctx context.Context) (int, error) {
	ids, err := s.repo.ListLate(ctx, s.clock.Now().Add(-lateAfter), expireBatchSize)
	if err != nil {
		return 0, apperr.Internal("booking_mark_late_failed", "could not list late walks", err)
	}

	var (
		marked int
		errs   []error
	)
	for _, id := range ids {
		var b Booking
		done := false
		err := s.tx.WithTx(ctx, func(ctx context.Context) error {
			var err error
			if b, err = s.repo.GetForUpdateByIDSkipLocked(ctx, id); err != nil {
				// Another worker has it; it handles the booking.
				if errors.Is(err, ErrBookingNotFound) {
					return nil
				}
				return err
			}
			// Started, cancelled, flagged or the owner reported missing
			// since it was listed.
			if b.Status != StatusConfirmed || b.IsLate || b.OwnerMissingAt != nil {
				return nil
			}

			b.IsLate = true
			if _, err := s.repo.UpdateState(ctx, b); err != nil {
				return err
			}
			done = true
			return nil
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("booking %d: %w", id, err))
			continue
		}
		if done {
			marked++
			s.publishChange(ctx, b)
			s.notifier.Notify(ctx, b.OwnerID, "walk_late",
				fmt.Sprintf("Your walker for %s is late. You can cancel for a full refund or keep waiting", b.Code), b.ID)
			s.notifier.Notify(ctx, b.WalkerID, "walk_late",
				fmt.Sprintf("You're late for %s. Start it now - the owner may cancel, and a late walk pays less", b.Code), b.ID)
		}
	}

	return marked, errors.Join(errs...)
}

// CancelNoShows cancels up to expireBatchSize confirmed walks that can no
// longer start (worker job, ST08, timeouts.go). Like ExpirePending, each
// booking gets its own transaction.
//
//   - Owner no-show (the walker reported them missing and the deadline
//     passed): the owner is refunded in full and the walker earns nothing -
//     the report is only the walker's word, so paying for it would invite
//     false ones. (An owner who cancels themselves after the report gets the
//     late-cancellation split instead: that's their own choice, not the
//     walker's word; see ownerRefund.)
//   - Walker no-show (the slot ended): the owner is refunded in full and the
//     walker earns nothing.
func (s *Service) CancelNoShows(ctx context.Context) (int, error) {
	ids, err := s.repo.ListNoShows(ctx, s.clock.Now(), ownerWait, expireBatchSize)
	if err != nil {
		return 0, apperr.Internal("booking_no_show_failed", "could not list no-show walks", err)
	}

	var (
		cancelled int
		errs      []error
	)
	for _, id := range ids {
		var b Booking
		done := false
		err := s.tx.WithTx(ctx, func(ctx context.Context) error {
			var err error
			if b, err = s.repo.GetForUpdateByIDSkipLocked(ctx, id); err != nil {
				// Another worker has it; it handles the booking.
				if errors.Is(err, ErrBookingNotFound) {
					return nil
				}
				return err
			}
			// Started or cancelled since it was listed.
			now := s.clock.Now()
			if b.Status != StatusConfirmed || now.Before(startClosesAt(b)) {
				return nil
			}

			// Full refund either way: the owner-missing report is the walker's
			// word alone, so paying them for it would invite false reports.
			ownerNoShow := b.OwnerMissingAt != nil
			reason := "The walker didn't start the walk"
			if ownerNoShow {
				reason = "The owner didn't hand over the dog"
			}
			refund := b.TotalPrice
			if err := s.payments.Refund(ctx, b.ID, refund, now); err != nil {
				return err
			}

			b.Status = StatusCancelled
			b.IsLate = !ownerNoShow
			b.CancelledAt = &now
			b.CancelledBy = new(sideSystem)
			b.CancellationReason = &reason
			b.RefundAmount = &refund
			if _, err := s.repo.UpdateState(ctx, b); err != nil {
				return err
			}
			done = true
			return nil
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("booking %d: %w", id, err))
			continue
		}
		if done {
			cancelled++
			s.publishChange(ctx, b)
			if b.OwnerMissingAt != nil {
				s.notifier.Notify(ctx, b.OwnerID, "owner_no_show",
					fmt.Sprintf("You didn't hand over the dog for %s, so it was cancelled. You've been refunded in full", b.Code), b.ID)
				s.notifier.Notify(ctx, b.WalkerID, "owner_no_show",
					fmt.Sprintf("The owner never showed up for %s, so it was cancelled", b.Code), b.ID)
				continue
			}
			s.notifier.Notify(ctx, b.OwnerID, "walk_no_show",
				fmt.Sprintf("Your walker never started %s, so it was cancelled. You've been refunded in full", b.Code), b.ID)
			s.notifier.Notify(ctx, b.WalkerID, "walk_no_show",
				fmt.Sprintf("You never started %s, so it was cancelled and the owner refunded", b.Code), b.ID)
		}
	}

	return cancelled, errors.Join(errs...)
}

// RemindUnended reminds the walker, once, of up to expireBatchSize walks
// still in progress endReminderAfter past their planned end (worker job,
// timeouts.go). Each booking gets its own transaction.
func (s *Service) RemindUnended(ctx context.Context) (int, error) {
	ids, err := s.repo.ListUnreminded(ctx, s.clock.Now(), endReminderAfter, expireBatchSize)
	if err != nil {
		return 0, apperr.Internal("booking_remind_failed", "could not list unfinished walks", err)
	}

	var (
		reminded int
		errs     []error
	)
	for _, id := range ids {
		var b Booking
		done := false
		err := s.tx.WithTx(ctx, func(ctx context.Context) error {
			var err error
			if b, err = s.repo.GetForUpdateByIDSkipLocked(ctx, id); err != nil {
				// Another worker has it; it handles the booking.
				if errors.Is(err, ErrBookingNotFound) {
					return nil
				}
				return err
			}
			// Ended or reminded since it was listed.
			now := s.clock.Now()
			if b.Status != StatusInProgress || b.EndRemindedAt != nil || now.Before(endReminderAt(b)) {
				return nil
			}

			b.EndRemindedAt = &now
			if _, err := s.repo.UpdateState(ctx, b); err != nil {
				return err
			}
			done = true
			return nil
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("booking %d: %w", id, err))
			continue
		}
		if done {
			reminded++
			s.notifier.Notify(ctx, b.WalkerID, "walk_end_reminder",
				fmt.Sprintf("Did you forget to end %s? End it with a photo, or it ends automatically", b.Code), b.ID)
		}
	}

	return reminded, errors.Join(errs...)
}

// AutoEnd completes up to expireBatchSize walks the walker never ended,
// autoEndFactor times their duration after starting (worker job,
// timeouts.go). There's no photo or early-end reason; the walker is paid as
// if they'd ended it, late penalty included. Each booking gets its own
// transaction.
func (s *Service) AutoEnd(ctx context.Context) (int, error) {
	ids, err := s.repo.ListOverdueEnds(ctx, s.clock.Now(), autoEndFactor, expireBatchSize)
	if err != nil {
		return 0, apperr.Internal("booking_auto_end_failed", "could not list unfinished walks", err)
	}

	var (
		ended int
		errs  []error
	)
	for _, id := range ids {
		var b Booking
		done := false
		err := s.tx.WithTx(ctx, func(ctx context.Context) error {
			var err error
			if b, err = s.repo.GetForUpdateByIDSkipLocked(ctx, id); err != nil {
				// Another worker has it; it handles the booking.
				if errors.Is(err, ErrBookingNotFound) {
					return nil
				}
				return err
			}
			// Ended since it was listed.
			now := s.clock.Now()
			if b.Status != StatusInProgress || now.Before(autoEndAt(b)) {
				return nil
			}

			b.EndedAt = &now
			if err := s.complete(ctx, &b, now, sideSystem); err != nil {
				return err
			}
			done = true
			return nil
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("booking %d: %w", id, err))
			continue
		}
		if done {
			ended++
			s.publishChange(ctx, b)
			s.notifier.Notify(ctx, b.OwnerID, "walk_completed",
				fmt.Sprintf("Walk %s was ended automatically: the walker didn't end it", b.Code)+lateRefundNote(b), b.ID)
			s.notifier.Notify(ctx, b.WalkerID, "walk_completed",
				fmt.Sprintf("Walk %s was ended automatically because you didn't end it", b.Code), b.ID)
		}
	}

	return ended, errors.Join(errs...)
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

// BusyWalkers reports which of walkerIDs a live booking already holds
// somewhere in [start, end), for matchmaking to drop from its results. It's
// the same hold Create checks, so search never lists a walker that booking
// would turn away as walker_unavailable. Plain types in and out, so the
// caller can declare an interface for it without importing this package.
func (s *Service) BusyWalkers(ctx context.Context, walkerIDs []int64, start, end time.Time) ([]int64, error) {
	if len(walkerIDs) == 0 {
		return nil, nil
	}

	busy, err := s.repo.BusyWalkers(ctx, walkerIDs, Slot{Start: start, End: end}, holdCutoffs(s.clock.Now()))
	if err != nil {
		return nil, apperr.Internal("walker_availability_failed", "could not check walker availability", err)
	}

	return busy, nil
}

// holdCutoffs is when unfinished bookings stop holding their slot, as of
// now. An unpaid one keeps it through paymentConfirmGrace, since a payment
// confirmed then still counts.
func holdCutoffs(now time.Time) HoldCutoffs {
	return HoldCutoffs{Pending: now, Unpaid: now.Add(-paymentConfirmGrace)}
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

// publishChange tells both sides of b, every open tab, that it changed.
// Call it after the change commits, and only once b is paid: the walker
// never sees an unpaid booking. A failed push is only logged: clients catch
// up on their next refetch.
func (s *Service) publishChange(ctx context.Context, b Booking) {
	data := changedEvent{BookingID: b.ID}
	for _, userID := range []int64{b.OwnerID, b.WalkerID} {
		if err := s.publisher.Publish(ctx, userID, eventChanged, data); err != nil {
			log.Printf("booking: push change of booking %d to user %d failed: %v", b.ID, userID, err)
		}
	}
}
