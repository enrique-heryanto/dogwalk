package matchmaking

import (
	"context"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/httpx"
)

type SearchService interface {
	Search(ctx context.Context, p SearchParams) ([]Match, error)
}

type Handler struct {
	service SearchService
}

func NewHandler(service SearchService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group. Anyone can search for
// walkers for one of their own dogs.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/walkers", h.Search)
}

func (h *Handler) Search(c *gin.Context) {
	ownerID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var q SearchWalkersQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		httpx.Error(c, httpx.ResolveBindError(q, err))
		return
	}

	// Binding succeeded, so the required pointers are non-nil.
	matches, err := h.service.Search(c.Request.Context(), SearchParams{
		OwnerID:     ownerID,
		DogID:       q.DogID,
		Latitude:    *q.Latitude,
		Longitude:   *q.Longitude,
		ScheduledAt: q.ScheduledAt,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newSearchResponse(matches))
}
