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

// Refund sends amount (whole rupiah, at most what was paid) of the booking's
// paid payment back - all of it, or part of it for a late cancellation. A
// payment is refunded at most once. The row is updated before the provider is
// called because this runs inside the caller's transaction: if the provider
// call fails, returning the error rolls the row back too, and the idempotency
// key makes the retry safe at the provider.
//
// shortcut: a commit that fails after the provider call succeeds leaves the owner refunded but the booking active;
// upgrade to an outbox (the tx only records a pending refund, a worker sends it to the provider after commit and retries) before running at real volume.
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

	provider, ok := s.providers[p.Provider]
	if !ok {
		return apperr.Internal("refund_failed", "could not refund the payment", fmt.Errorf("provider %q not configured", p.Provider))
	}

	if _, err := s.repo.MarkRefunded(ctx, p.ID, amount, refundedAt); err != nil {
		return apperr.Internal("refund_record_failed", "could not record the refund", err)
	}

	err = provider.Refund(ctx, RefundParams{
		CheckoutRef:    p.CheckoutRef,
		PaymentRef:     p.PaymentRef,
		Amount:         amount,
		IdempotencyKey: fmt.Sprintf("refund-payment-%d", p.ID),
	})
	if err != nil {
		return apperr.Internal("refund_failed", "could not refund the payment", err)
	}

	return nil
}

// CancelCheckout closes the booking's open checkout, if any, so it can't be
// paid any more. If the provider reports it was paid in the meantime, the
// attempt is left pending: the paid webhook will arrive, find the booking no
// longer awaiting payment, and refund it.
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

	provider, ok := s.providers[p.Provider]
	if !ok {
		return apperr.Internal("checkout_expire_failed", "could not close the payment", fmt.Errorf("provider %q not configured", p.Provider))
	}

	expired, err := provider.ExpireCheckout(ctx, p.CheckoutRef)
	if err != nil {
		return apperr.Internal("checkout_expire_failed", "could not close the payment", err)
	}
	if !expired {
		// The provider says the checkout was completed, but the row is still
		// pending. Either the paid webhook hasn't been applied yet (its retry
		// will mark it paid and refund it, since the booking is no longer
		// waiting for payment), or a delayed payment method is still
		// settling and may never pay. If no paid webhook ever lands, nothing
		// else will notice, so leave a trail for manual reconciliation.
		log.Printf("payment %d (booking %d): %s checkout %q was completed but the payment is still pending; if no paid webhook follows, check its payment status with the provider and refund manually if it was paid",
			p.ID, bookingID, p.Provider, p.CheckoutRef)
		return nil
	}

	if err := s.repo.MarkExpired(ctx, p.ID); err != nil {
		return apperr.Internal("payment_update_failed", "could not record the payment", err)
	}

	return nil
}
