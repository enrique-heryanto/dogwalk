package review

import (
	"context"
	"strconv"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/apperr"
	"dogwalk/pkg/httpx"
)

type ReviewService interface {
	Create(ctx context.Context, params CreateParams) (CreateResult, error)
	List(ctx context.Context, params ListUserParams) (Page[ListedReview], error)
	ListDog(ctx context.Context, params ListParams) (Page[ListedDogReview], error)
}

type Handler struct {
	service ReviewService
}

func NewHandler(service ReviewService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group. No route is role-limited:
// both parties review a walk (the service works out the caller's side from
// the booking), and anyone signed in can read a walker's, owner's or dog's
// reviews.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/bookings/:id/reviews", h.Create)
	rg.GET("/users/:id/reviews", h.List)
	rg.GET("/dogs/:id/reviews", h.ListDog)
}

func (h *Handler) Create(c *gin.Context) {
	reviewerID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	// A non-integer :id is reported like any booking the caller can't see.
	bookingID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.Error(c, errBookingNotFound())
		return
	}

	var req CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	params := CreateParams{
		BookingID:  bookingID,
		ReviewerID: reviewerID,
		Rating:     req.Rating,
		Comment:    req.Comment,
	}
	if req.Dog != nil {
		params.Dog = &DogReviewParams{Rating: req.Dog.Rating, Comment: req.Dog.Comment}
	}

	res, err := h.service.Create(c.Request.Context(), params)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.Created(c, newCreateReviewResponse(res))
}

func (h *Handler) List(c *gin.Context) {
	userID, ok := subjectID(c, errUserNotFound())
	if !ok {
		return
	}

	var q ListUserReviewsQuery
	if !bindQuery(c, &q) {
		return
	}

	page, err := h.service.List(c.Request.Context(), ListUserParams{
		ListParams: ListParams{SubjectID: userID, Before: q.Before, Limit: q.Limit},
		Role:       q.As,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newListResponse(page, newListedReviewResponse))
}

func (h *Handler) ListDog(c *gin.Context) {
	dogID, ok := subjectID(c, errDogNotFound())
	if !ok {
		return
	}

	var q ListReviewsQuery
	if !bindQuery(c, &q) {
		return
	}

	page, err := h.service.ListDog(c.Request.Context(), ListParams{SubjectID: dogID, Before: q.Before, Limit: q.Limit})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newListResponse(page, newListedDogReviewResponse))
}

// subjectID checks the caller is signed in and reads the :id path param of a
// list route, writing the error response itself when either fails. A
// non-integer :id is reported as notFound, the same as an id that doesn't
// exist.
func subjectID(c *gin.Context, notFound *apperr.Error) (int64, bool) {
	if _, ok := middleware.UserID(c); !ok {
		httpx.Error(c, errUnauthenticated())
		return 0, false
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.Error(c, notFound)
		return 0, false
	}

	return id, true
}

// bindQuery binds the query string into q (a pointer), writing the error
// response itself on failure.
func bindQuery(c *gin.Context, q any) bool {
	if err := c.ShouldBindQuery(q); err != nil {
		httpx.Error(c, httpx.ResolveBindError(q, err))
		return false
	}
	return true
}
