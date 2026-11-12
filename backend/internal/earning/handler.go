package earning

import (
	"context"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/httpx"
)

type EarningService interface {
	List(ctx context.Context, params ListParams) (Page, error)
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

	var q ListEarningsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		httpx.Error(c, httpx.ResolveBindError(q, err))
		return
	}

	page, err := h.service.List(c.Request.Context(), ListParams{WalkerID: userID, Before: q.Before, Limit: q.Limit})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newEarningsResponse(page))
}
