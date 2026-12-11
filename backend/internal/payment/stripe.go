package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/stripe/stripe-go/v86"
	"github.com/stripe/stripe-go/v86/webhook"
)

const (
	// stripeMinCheckoutLifetime is the shortest expiry Stripe accepts for a
	// Checkout Session (30 minutes, plus a margin for clock skew). Booking's
	// payment window matches the 30 minutes and closes the session itself
	// when that lapses.
	stripeMinCheckoutLifetime = 31 * time.Minute

	// stripeMinorUnits converts whole rupiah to the amount Stripe expects.
	// Stripe treats IDR as a two-decimal currency, so Rp 50.000 is 5000000.
	stripeMinorUnits = 100

	// stripeRequestTimeout bounds one HTTP attempt; with 1 retry a call can
	// take up to twice this.
	stripeRequestTimeout = 5 * time.Second
)

type StripeOptions struct {
	SecretKey     string
	WebhookSecret string
	// APIBase overrides api.stripe.com, e.g. for the local emulator. Empty
	// means real Stripe.
	APIBase   string
	ProductID string
	Currency  string
	// SimulateRefunds skips the refunds API. The emulator has none.
	SimulateRefunds bool
}

// StripeProvider uses Stripe Checkout: every attempt creates a one-off Price
// for the booking's amount and a Checkout Session for it.
type StripeProvider struct {
	client *stripe.Client
	opts   StripeOptions
}

func NewStripeProvider(opts StripeOptions) *StripeProvider {
	// CreateCheckout runs under Pay's booking row lock and DB connection, and
	// the payment worker sends its tasks one at a time, so the SDK defaults
	// (80s timeout, 2 retries) could stall either for minutes.
	cfg := &stripe.BackendConfig{
		HTTPClient:        &http.Client{Timeout: stripeRequestTimeout},
		MaxNetworkRetries: stripe.Int64(1),
	}
	if opts.APIBase != "" {
		cfg.URL = stripe.String(opts.APIBase)
	}

	return &StripeProvider{
		client: stripe.NewClient(opts.SecretKey, stripe.WithBackends(stripe.NewBackendsWithConfig(cfg))),
		opts:   opts,
	}
}

func (p *StripeProvider) Name() string {
	return "stripe"
}

// CreateCheckout creates a Price for the amount, then a Checkout Session
// selling it. A Price is used instead of inline price_data because the local
// emulator only accepts existing prices; real Stripe takes either.
func (p *StripeProvider) CreateCheckout(ctx context.Context, params CheckoutParams) (Checkout, error) {
	price, err := p.client.V1Prices.Create(ctx, &stripe.PriceCreateParams{
		Product:    stripe.String(p.opts.ProductID),
		UnitAmount: stripe.Int64(params.Amount * stripeMinorUnits),
		Currency:   stripe.String(p.opts.Currency),
	})
	if err != nil {
		return Checkout{}, fmt.Errorf("create stripe price: %w", err)
	}

	sessionParams := &stripe.CheckoutSessionCreateParams{
		Mode: stripe.String(string(stripe.CheckoutSessionModePayment)),
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{Price: stripe.String(price.ID), Quantity: stripe.Int64(1)},
		},
		SuccessURL: stripe.String(params.SuccessURL),
		CancelURL:  stripe.String(params.CancelURL),
		ExpiresAt:  stripe.Int64(time.Now().Add(stripeMinCheckoutLifetime).Unix()),
	}
	sessionParams.AddMetadata("booking_id", strconv.FormatInt(params.BookingID, 10))

	session, err := p.client.V1CheckoutSessions.Create(ctx, sessionParams)
	if err != nil {
		return Checkout{}, fmt.Errorf("create stripe checkout session: %w", err)
	}

	return Checkout{Ref: session.ID, URL: session.URL, Currency: p.opts.Currency}, nil
}

// ExpireCheckout expires the session. Stripe refuses to expire a session
// that isn't open, so on failure the session is fetched to tell "already
// expired" (fine) from "already paid" (report false) from a real error.
func (p *StripeProvider) ExpireCheckout(ctx context.Context, checkoutRef string) (bool, error) {
	_, expireErr := p.client.V1CheckoutSessions.Expire(ctx, checkoutRef, nil)
	if expireErr == nil {
		return true, nil
	}

	session, err := p.client.V1CheckoutSessions.Retrieve(ctx, checkoutRef, nil)
	if err != nil {
		return false, fmt.Errorf("expire stripe checkout session: %w (retrieve: %v)", expireErr, err)
	}

	switch session.Status {
	case stripe.CheckoutSessionStatusExpired:
		return true, nil
	case stripe.CheckoutSessionStatusComplete:
		return false, nil
	default:
		return false, fmt.Errorf("expire stripe checkout session: %w", expireErr)
	}
}

func (p *StripeProvider) Refund(ctx context.Context, params RefundParams) error {
	if p.opts.SimulateRefunds {
		log.Printf("stripe: simulated refund of %d for checkout %s", params.Amount, params.CheckoutRef)
		return nil
	}

	if params.PaymentRef == nil || *params.PaymentRef == "" {
		return fmt.Errorf("stripe refund: checkout %s has no payment intent", params.CheckoutRef)
	}

	// Always explicit: a cancellation inside the late window refunds only part.
	refundParams := &stripe.RefundCreateParams{
		PaymentIntent: params.PaymentRef,
		Amount:        stripe.Int64(params.Amount * stripeMinorUnits),
	}
	refundParams.SetIdempotencyKey(params.IdempotencyKey)
	if _, err := p.client.V1Refunds.Create(ctx, refundParams); err != nil {
		return fmt.Errorf("create stripe refund: %w", err)
	}

	return nil
}

// stripeEvent is the part of a Checkout Session event this domain reads.
// It's decoded by hand rather than with webhook.ConstructEvent, which also
// rejects events whose api_version differs from the SDK's - the emulator
// doesn't send one, and the fields read here are stable across versions.
type stripeEvent struct {
	Type string `json:"type"`
	Data struct {
		Object struct {
			ID            string `json:"id"`
			PaymentStatus string `json:"payment_status"`
			PaymentIntent string `json:"payment_intent"`
		} `json:"object"`
	} `json:"data"`
}

func (p *StripeProvider) ParseWebhook(header http.Header, body []byte) (Event, error) {
	if err := webhook.ValidatePayload(body, header.Get("Stripe-Signature"), p.opts.WebhookSecret); err != nil {
		return Event{}, fmt.Errorf("%w: %v", ErrInvalidSignature, err)
	}

	var e stripeEvent
	if err := json.Unmarshal(body, &e); err != nil {
		return Event{}, fmt.Errorf("decode stripe event: %w", err)
	}
	if e.Data.Object.ID == "" {
		return Event{}, errors.New("decode stripe event: missing checkout session id")
	}

	ev := Event{CheckoutRef: e.Data.Object.ID, PaymentRef: e.Data.Object.PaymentIntent}
	switch e.Type {
	case "checkout.session.completed":
		// A delayed method (e.g. bank transfer) completes the session
		// unpaid and pays later, via async_payment_succeeded.
		if e.Data.Object.PaymentStatus == "paid" {
			ev.Kind = EventPaid
		}
	case "checkout.session.async_payment_succeeded":
		ev.Kind = EventPaid
	case "checkout.session.expired":
		ev.Kind = EventExpired
	}

	return ev, nil
}
