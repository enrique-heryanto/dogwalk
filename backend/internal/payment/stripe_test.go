package payment

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stripe/stripe-go/v86/webhook"
)

func TestParseWebhookKind(t *testing.T) {
	const secret = "whsec_test"
	p := NewStripeProvider(StripeOptions{WebhookSecret: secret})

	tests := []struct {
		name, eventType, paymentStatus string
		want                           EventKind
	}{
		{"completed unpaid (delayed method)", "checkout.session.completed", "unpaid", EventIgnored},
		{"completed paid", "checkout.session.completed", "paid", EventPaid},
		{"async payment succeeded", "checkout.session.async_payment_succeeded", "paid", EventPaid},
		{"expired", "checkout.session.expired", "unpaid", EventExpired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := []byte(`{"type":"` + tt.eventType + `","data":{"object":{"id":"cs_1","payment_status":"` + tt.paymentStatus + `","payment_intent":"pi_1"}}}`)
			signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: body, Secret: secret})
			ev, err := p.ParseWebhook(http.Header{"Stripe-Signature": {signed.Header}}, body)
			if err != nil {
				t.Fatal(err)
			}
			if ev.Kind != tt.want {
				t.Errorf("Kind = %v, want %v", ev.Kind, tt.want)
			}
		})
	}

	t.Run("wrong secret", func(t *testing.T) {
		body := []byte(`{"type":"checkout.session.completed","data":{"object":{"id":"cs_1","payment_status":"paid"}}}`)
		signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: body, Secret: "whsec_other"})
		if _, err := p.ParseWebhook(http.Header{"Stripe-Signature": {signed.Header}}, body); !errors.Is(err, ErrInvalidSignature) {
			t.Errorf("err = %v, want ErrInvalidSignature", err)
		}
	})
}
