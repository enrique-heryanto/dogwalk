package notification

import (
	"context"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/httpx"
)

type SubscriptionService interface {
	Subscribe(ctx context.Context, params SubscribeParams) error
	Unsubscribe(ctx context.Context, userID int64, endpoint string) error
}

type Handler struct {
	service SubscriptionService
}

func NewHandler(service SubscriptionService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/push-subscriptions", h.Subscribe)
	rg.DELETE("/push-subscriptions", h.Unsubscribe)
}

func (h *Handler) Subscribe(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var req SubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	err := h.service.Subscribe(c.Request.Context(), SubscribeParams{
		UserID:   userID,
		Endpoint: req.Endpoint,
		P256dh:   req.Keys.P256dh,
		Auth:     req.Keys.Auth,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.NoContent(c)
}

// Unsubscribe is called on logout, so a shared browser stops receiving the
// previous user's notifications.
func (h *Handler) Unsubscribe(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var req UnsubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	if err := h.service.Unsubscribe(c.Request.Context(), userID, req.Endpoint); err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.NoContent(c)
}
