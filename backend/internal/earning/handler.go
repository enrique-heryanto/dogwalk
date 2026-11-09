package earning

import (
	"context"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/httpx"
)

type EarningService interface {
	Summary(ctx context.Context, walkerID int64) (Summary, error)
}

type Handler struct {
	service EarningService
}

func NewHandler(service EarningService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group. There's no walker role: a
// caller's earnings are whatever walks they've been paid for, if any.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/earnings", h.List)
}

func (h *Handler) List(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	summary, err := h.service.Summary(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newEarningsResponse(summary))
}
