package payment

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"dogwalk/pkg/apperr"
)

type Repository interface {
	Create(ctx context.Context, n NewPayment) (Payment, error)
	FindLive(ctx context.Context, bookingID int64) (Payment, error)
	GetByCheckoutRef(ctx context.Context, provider, checkoutRef string) (Payment, error)
	SetPaymentRef(ctx context.Context, id int64, paymentRef string) error
	MarkPaid(ctx context.Context, id int64, paidAt time.Time) (bool, error)
	MarkExpired(ctx context.Context, id int64) error
	MarkRefunded(ctx context.Context, id, amount int64, refundedAt time.Time) (bool, error)
	CreateTask(ctx context.Context, paymentID int64, kind string, amount *int64) error
	ClaimTasks(ctx context.Context, limit int, lease time.Duration) ([]Task, error)
	FinishTask(ctx context.Context, id int64) error
	RetryTask(ctx context.Context, id int64, delay time.Duration, lastError string) error
	FailTask(ctx context.Context, id int64, lastError string) error
}

const (
	// taskBatchSize is how many tasks one RunTasks claims.
	taskBatchSize = 20
	// taskLease keeps a claimed task from being claimed again while it's being
	// sent. It outlasts the job's timeout (app.Jobs, 50s), so a task is only
	// re-claimed once the worker that took it is done or dead.
	taskLease = 2 * time.Minute
	// taskMaxAttempts gives up on a task after this many tries. With
	// taskBackoff that's about 5 hours, well inside Stripe's 24-hour
	// idempotency-key window, so a late retry can't refund twice.
	taskMaxAttempts = 10
)

// taskBackoff is the wait after a task's attempts-th failure: 2, 4, 8 ...
// minutes, capped at an hour.
func taskBackoff(attempts int) time.Duration {
	if attempts >= 6 {
		return time.Hour
	}
	return time.Minute << attempts
}

// Provider is one payment gateway with a hosted checkout page (Stripe
// Checkout today; Midtrans Snap or Xendit Invoice would be further
// implementations). Amounts are whole rupiah - converting to the gateway's
// own unit is the provider's job.
type Provider interface {
	// Name identifies the provider in payments.provider and in the webhook
	// route, /webhooks/payments/:provider.
	Name() string
	CreateCheckout(ctx context.Context, p CheckoutParams) (Checkout, error)
	// ExpireCheckout closes an open checkout so it can no longer be paid. It
	// reports false when the checkout couldn't be closed because it was
	// already paid - the paid webhook is then on its way.
	ExpireCheckout(ctx context.Context, checkoutRef string) (bool, error)
	Refund(ctx context.Context, p RefundParams) error
	// ParseWebhook verifies the request came from the provider and
	// normalizes it. It returns ErrInvalidSignature when verification fails.
	ParseWebhook(header http.Header, body []byte) (Event, error)
}

// ErrInvalidSignature is returned by Provider.ParseWebhook for a request that
// fails signature verification.
var ErrInvalidSignature = errors.New("invalid webhook signature")

type CheckoutParams struct {
	BookingID  int64
	Amount     int64
	SuccessURL string
	CancelURL  string
}

type Checkout struct {
	Ref      string
	URL      string
	Currency string
}

type RefundParams struct {
	CheckoutRef string
	// PaymentRef is the provider's payment id, when the webhook carried one.
	PaymentRef *string
	Amount     int64
	// IdempotencyKey makes a retried refund (e.g. after the surrounding
	// transaction failed to commit) a no-op at the provider.
	IdempotencyKey string
}

type EventKind int

const (
	EventIgnored EventKind = iota
	EventPaid
	EventExpired
)

// Event is a provider webhook reduced to what this domain acts on.
type Event struct {
	Kind        EventKind
	CheckoutRef string
	PaymentRef  string
}

// WebhookResult tells the handler what a webhook means for the booking. It's
// only meaningful when Kind is EventPaid.
type WebhookResult struct {
	Kind      EventKind
	BookingID int64
	PaymentID int64
}

type Service struct {
	repo        Repository
	frontendURL string
	active      Provider
	providers   map[string]Provider
}

// NewService takes the providers this deployment supports. The first one is
// used for new checkouts; every one of them can still deliver webhooks, so a
// provider can be swapped without stranding attempts already open on the old
// one.
func NewService(repo Repository, frontendURL string, providers ...Provider) *Service {
	byName := make(map[string]Provider, len(providers))
	for _, p := range providers {
		byName[p.Name()] = p
	}

	return &Service{
		repo:        repo,
		frontendURL: frontendURL,
		active:      providers[0],
		providers:   byName,
	}
}

// StartCheckout returns the hosted checkout URL for the booking. An attempt
// that's still open is reused, so "continue payment" after leaving the app
// lands on the same checkout instead of opening a second one. Callers
// serialize this per booking (booking holds the booking's row lock), so two
// attempts can't be created side by side.
func (s *Service) StartCheckout(ctx context.Context, bookingID, amount int64) (string, error) {
	live, err := s.repo.FindLive(ctx, bookingID)
	switch {
	case err == nil && live.Status == StatusPending:
		return live.CheckoutURL, nil
	case err == nil:
		return "", errAlreadyPaid()
	case !errors.Is(err, ErrPaymentNotFound):
		return "", apperr.Internal("payment_read_failed", "could not load the payment", err)
	}

	resultURL := fmt.Sprintf("%s/bookings/%d/payment?result=", s.frontendURL, bookingID)
	checkout, err := s.active.CreateCheckout(ctx, CheckoutParams{
		BookingID:  bookingID,
		Amount:     amount,
		SuccessURL: resultURL + "success",
		CancelURL:  resultURL + "cancel",
	})
	if err != nil {
		return "", apperr.Internal("checkout_create_failed", "could not start the payment", err)
	}

	_, err = s.repo.Create(ctx, NewPayment{
		BookingID:   bookingID,
		Provider:    s.active.Name(),
		CheckoutRef: checkout.Ref,
		CheckoutURL: checkout.URL,
		Amount:      amount,
		Currency:    checkout.Currency,
		Status:      StatusPending,
	})
	if err != nil {
		return "", apperr.Internal("payment_record_failed", "could not record the payment", err)
	}

	return checkout.URL, nil
}

// HandleWebhook verifies and records a provider webhook. A paid event only
// records the provider's payment id here; marking the attempt paid happens
// in MarkPaid, inside the booking transaction that decides what the payment
// is for.
func (s *Service) HandleWebhook(ctx context.Context, providerName string, header http.Header, body []byte) (WebhookResult, error) {
	provider, ok := s.providers[providerName]
	if !ok {
		return WebhookResult{}, errProviderNotFound()
	}

	event, err := provider.ParseWebhook(header, body)
	if err != nil {
		if errors.Is(err, ErrInvalidSignature) {
			return WebhookResult{}, errInvalidSignature()
		}
		return WebhookResult{}, apperr.Malformed("malformed_webhook", "webhook payload is malformed")
	}
	if event.Kind == EventIgnored {
		return WebhookResult{Kind: EventIgnored}, nil
	}

	p, err := s.repo.GetByCheckoutRef(ctx, providerName, event.CheckoutRef)
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			// Not one of ours (another app sharing the account, or a row
			// purged since). Acknowledge it so the provider stops retrying.
			log.Printf("payment webhook: %s checkout %q has no payment row; ignored", providerName, event.CheckoutRef)
			return WebhookResult{Kind: EventIgnored}, nil
		}
		return WebhookResult{}, apperr.Internal("payment_read_failed", "could not load the payment", err)
	}

	switch event.Kind {
	case EventPaid:
		if event.PaymentRef != "" {
			if err := s.repo.SetPaymentRef(ctx, p.ID, event.PaymentRef); err != nil {
				return WebhookResult{}, apperr.Internal("payment_update_failed", "could not record the payment", err)
			}
		}
		return WebhookResult{Kind: EventPaid, BookingID: p.BookingID, PaymentID: p.ID}, nil
	case EventExpired:
		if err := s.repo.MarkExpired(ctx, p.ID); err != nil {
			return WebhookResult{}, apperr.Internal("payment_update_failed", "could not record the payment", err)
		}
		return WebhookResult{Kind: EventExpired, BookingID: p.BookingID, PaymentID: p.ID}, nil
	default:
		return WebhookResult{Kind: EventIgnored}, nil
	}
}

// MarkPaid records that the attempt was paid. It reports false if it already
// was, i.e. the webhook is a repeat and has been handled before.
func (s *Service) MarkPaid(ctx context.Context, paymentID int64, paidAt time.Time) (bool, error) {
	changed, err := s.repo.MarkPaid(ctx, paymentID, paidAt)
	if err != nil {
		return false, apperr.Internal("payment_update_failed", "could not record the payment", err)
	}

	return changed, nil
}

// Refund records that amount (whole rupiah, at most what was paid) of the
// booking's paid payment goes back - all of it, or part of it for a late
// cancellation. A payment is refunded at most once. It runs in the caller's
// transaction and only queues the provider call: RunTasks sends it after the
// commit, so a refund is sent if and only if the change that caused it
// committed.
func (s *Service) Refund(ctx context.Context, bookingID, amount int64, refundedAt time.Time) error {
	p, err := s.repo.FindLive(ctx, bookingID)
	if err != nil || p.Status != StatusPaid {
		if err == nil {
			err = fmt.Errorf("live payment %d is %s, not paid", p.ID, p.Status)
		}
		return apperr.Internal("refund_failed", "could not find the payment to refund", err)
	}
	if amount <= 0 || amount > p.Amount {
		return apperr.Internal("refund_failed", "could not refund the payment",
			fmt.Errorf("refund of %d is outside payment %d's amount %d", amount, p.ID, p.Amount))
	}

	if _, ok := s.providers[p.Provider]; !ok {
		return apperr.Internal("refund_failed", "could not refund the payment", fmt.Errorf("provider %q not configured", p.Provider))
	}

	// Only the call that moves it out of paid queues a refund.
	changed, err := s.repo.MarkRefunded(ctx, p.ID, amount, refundedAt)
	if err == nil && !changed {
		err = fmt.Errorf("payment %d is no longer paid", p.ID)
	}
	if err != nil {
		return apperr.Internal("refund_record_failed", "could not record the refund", err)
	}
	if err := s.repo.CreateTask(ctx, p.ID, TaskRefund, &amount); err != nil {
		return apperr.Internal("refund_record_failed", "could not record the refund", err)
	}

	return nil
}

// CancelCheckout queues closing the booking's open checkout, if any, so it
// can't be paid any more. It runs in the caller's transaction; RunTasks closes
// the checkout after the commit. The attempt stays pending until then: if the
// owner pays first, the paid webhook still finds it pending, sees the booking
// no longer awaiting payment, and refunds it.
func (s *Service) CancelCheckout(ctx context.Context, bookingID int64) error {
	p, err := s.repo.FindLive(ctx, bookingID)
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			return nil
		}
		return apperr.Internal("payment_read_failed", "could not load the payment", err)
	}
	if p.Status != StatusPending {
		return nil
	}

	if err := s.repo.CreateTask(ctx, p.ID, TaskExpireCheckout, nil); err != nil {
		return apperr.Internal("checkout_expire_failed", "could not close the payment", err)
	}

	return nil
}

// RunTasks sends up to taskBatchSize queued provider calls (worker job), with
// no transaction open. A failed one is retried with backoff and given up on
// after taskMaxAttempts; a given-up refund is money owed, so it's logged for
// someone to send by hand. It returns how many it sent and every failure,
// joined.
func (s *Service) RunTasks(ctx context.Context) (int, error) {
	tasks, err := s.repo.ClaimTasks(ctx, taskBatchSize, taskLease)
	if err != nil {
		return 0, fmt.Errorf("claim payment tasks: %w", err)
	}

	var (
		sent int
		errs []error
	)
	for _, t := range tasks {
		runErr := s.runTask(ctx, t)
		var err error
		switch {
		case runErr == nil:
			err = s.repo.FinishTask(ctx, t.ID)
			sent++
		case t.Attempts >= taskMaxAttempts:
			log.Printf("payment task %d (%s, payment %d, booking %d) gave up after %d attempts, needs manual handling: %v",
				t.ID, t.Kind, t.PaymentID, t.BookingID, t.Attempts, runErr)
			err = s.repo.FailTask(ctx, t.ID, runErr.Error())
		default:
			err = s.repo.RetryTask(ctx, t.ID, taskBackoff(t.Attempts), runErr.Error())
		}
		if runErr != nil {
			errs = append(errs, fmt.Errorf("payment task %d: %w", t.ID, runErr))
		}
		// The lease still covers a task whose result wasn't saved: it's sent
		// again later, which the idempotency key / expire check make safe.
		if err != nil {
			errs = append(errs, fmt.Errorf("payment task %d: save result: %w", t.ID, err))
		}
	}

	return sent, errors.Join(errs...)
}

// runTask makes one task's provider call.
func (s *Service) runTask(ctx context.Context, t Task) error {
	provider, ok := s.providers[t.Provider]
	if !ok {
		return fmt.Errorf("provider %q not configured", t.Provider)
	}

	switch t.Kind {
	case TaskRefund:
		if t.Amount == nil {
			return errors.New("refund task has no amount")
		}
		return provider.Refund(ctx, RefundParams{
			CheckoutRef:    t.CheckoutRef,
			PaymentRef:     t.PaymentRef,
			Amount:         *t.Amount,
			IdempotencyKey: fmt.Sprintf("refund-payment-%d", t.PaymentID),
		})

	case TaskExpireCheckout:
		expired, err := provider.ExpireCheckout(ctx, t.CheckoutRef)
		if err != nil {
			return err
		}
		if !expired {
			// The provider says the checkout was completed, but the row is still
			// pending. Either the paid webhook hasn't been applied yet (its retry
			// will mark it paid and refund it, since the booking is no longer
			// waiting for payment), or a delayed payment method is still
			// settling and may never pay. If no paid webhook ever lands, nothing
			// else will notice, so leave a trail for manual reconciliation.
			log.Printf("payment %d (booking %d): %s checkout %q was completed but the payment is still pending; if no paid webhook follows, check its payment status with the provider and refund manually if it was paid",
				t.PaymentID, t.BookingID, t.Provider, t.CheckoutRef)
			return nil
		}
		return s.repo.MarkExpired(ctx, t.PaymentID)

	default:
		return fmt.Errorf("unknown task kind %q", t.Kind)
	}
}
