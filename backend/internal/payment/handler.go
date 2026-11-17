package payment

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/apperr"
	"dogwalk/pkg/httpx"
)

// maxWebhookBytes caps a webhook body. Provider events are a few KiB.
const maxWebhookBytes = 64 << 10

// webhookDeadline bounds a webhook, which can refund (a payment that lands
// after its booking was cancelled). It outlives the provider's connection so a
// dropped one can't roll back a refund Stripe already sent.
const webhookDeadline = 30 * time.Second

type WebhookService interface {
	HandleWebhook(ctx context.Context, provider string, header http.Header, body []byte) (WebhookResult, error)
}

// PaymentConfirmer is what a confirmed payment is for (booking). It decides
// whether the payment still counts and refunds it if not.
type PaymentConfirmer interface {
	ConfirmPayment(ctx context.Context, bookingID, paymentID int64) error
}

type Handler struct {
	service   WebhookService
	confirmer PaymentConfirmer
}

func NewHandler(service WebhookService, confirmer PaymentConfirmer) *Handler {
	return &Handler{service: service, confirmer: confirmer}
}

// RegisterRoutes expects an unauthenticated group: the provider calls this,
// not a user, and proves who it is with the webhook signature instead.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/webhooks/payments/:provider", middleware.MaxBodySize(maxWebhookBytes), middleware.DetachedDeadline(webhookDeadline), h.Webhook)
}

// Webhook acknowledges with 200 once the event is handled (or deliberately
// ignored). Any non-2xx makes the provider retry later, which is what a 5xx
// should do and a bad signature shouldn't need.
func (h *Handler) Webhook(c *gin.Context) {
	// The signature covers the exact bytes sent, so the raw body is read
	// as-is - never bound or re-encoded before verification.
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			httpx.Error(c, apperr.Malformed("webhook_too_large", "webhook body is too large"))
			return
		}
		httpx.Error(c, apperr.Malformed("malformed_webhook", "could not read the webhook body"))
		return
	}

	ctx := c.Request.Context()
	result, err := h.service.HandleWebhook(ctx, c.Param("provider"), c.Request.Header, body)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	if result.Kind == EventPaid {
		if err := h.confirmer.ConfirmPayment(ctx, result.BookingID, result.PaymentID); err != nil {
			httpx.Error(c, err)
			return
		}
		log.Printf("payment webhook: booking %d payment %d confirmed", result.BookingID, result.PaymentID)
	}

	httpx.OK(c, gin.H{"received": true})
}
