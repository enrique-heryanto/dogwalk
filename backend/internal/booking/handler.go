package booking

import (
	"context"
	"strconv"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/httpx"
)

type BookingService interface {
	Create(ctx context.Context, params CreateParams) (Booking, string, error)
	Pay(ctx context.Context, ownerID, bookingID int64) (Booking, string, error)
	Accept(ctx context.Context, walkerID, bookingID int64) (Booking, error)
	Reject(ctx context.Context, walkerID, bookingID int64) (Booking, error)
	Cancel(ctx context.Context, ownerID, bookingID int64) (Booking, error)
	Get(ctx context.Context, p Party, userID, bookingID int64) (Booking, error)
	List(ctx context.Context, userID int64) ([]ListedBooking, error)
}

type Handler struct {
	service BookingService
}

func NewHandler(service BookingService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group. Reads are open to both
// roles and scoped to the caller's side of the booking; each transition is
// limited to the role that performs it.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	owner := middleware.RequireRole(middleware.RolePetOwner)
	walker := middleware.RequireRole(middleware.RoleWalker)

	rg.POST("/bookings", owner, h.Create)
	rg.GET("/bookings", h.List)
	rg.GET("/bookings/:id", h.Get)
	rg.POST("/bookings/:id/pay", owner, h.Pay)
	rg.POST("/bookings/:id/cancel", owner, h.Cancel)
	rg.POST("/bookings/:id/accept", walker, h.Accept)
	rg.POST("/bookings/:id/reject", walker, h.Reject)
}

func (h *Handler) Create(c *gin.Context) {
	ownerID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var req CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	// Binding succeeded, so the required pointers are non-nil.
	b, checkoutURL, err := h.service.Create(c.Request.Context(), CreateParams{
		OwnerID:      ownerID,
		WalkerID:     req.WalkerID,
		DogID:        req.DogID,
		ScheduledAt:  req.ScheduledAt,
		Address:      req.Address,
		Latitude:     *req.Latitude,
		Longitude:    *req.Longitude,
		Instructions: req.Instructions,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	res := CreateBookingResponse{Booking: newBookingResponse(b, PartyOwner)}
	if checkoutURL != "" {
		res.CheckoutURL = &checkoutURL
	}
	httpx.Created(c, res)
}

func (h *Handler) List(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	// Both sides at once, never filtered by role: any account can be owner on
	// one booking and walker on another. Clients tell them apart by owner_id
	// and walker_id.
	bookings, err := h.service.List(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingListResponse(bookings, userID))
}

func (h *Handler) Get(c *gin.Context) {
	userID, bookingID, ok := callerAndBookingID(c)
	if !ok {
		return
	}

	party := callerParty(c)
	b, err := h.service.Get(c.Request.Context(), party, userID, bookingID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingResponse(b, party))
}

func (h *Handler) Pay(c *gin.Context) {
	ownerID, bookingID, ok := callerAndBookingID(c)
	if !ok {
		return
	}

	b, checkoutURL, err := h.service.Pay(c.Request.Context(), ownerID, bookingID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, PayResponse{
		CheckoutURL: checkoutURL,
		Booking:     newBookingResponse(b, PartyOwner),
	})
}

func (h *Handler) Cancel(c *gin.Context) {
	h.transition(c, PartyOwner, h.service.Cancel)
}

func (h *Handler) Accept(c *gin.Context) {
	h.transition(c, PartyWalker, h.service.Accept)
}

func (h *Handler) Reject(c *gin.Context) {
	h.transition(c, PartyWalker, h.service.Reject)
}

// transition runs a body-less state change on the caller's booking. party is
// fixed per route by its RequireRole guard.
func (h *Handler) transition(c *gin.Context, party Party, fn func(ctx context.Context, userID, bookingID int64) (Booking, error)) {
	userID, bookingID, ok := callerAndBookingID(c)
	if !ok {
		return
	}

	b, err := fn(c.Request.Context(), userID, bookingID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingResponse(b, party))
}

// callerParty maps the caller's role to their side of a booking. Anything
// that isn't a walker is treated as an owner, which only ever narrows what
// they can see to bookings they made.
func callerParty(c *gin.Context) Party {
	if role, _ := middleware.Role(c); role == middleware.RoleWalker {
		return PartyWalker
	}
	return PartyOwner
}

// callerAndBookingID reads the authenticated user's id and the :id path
// param, writing the error response itself when either is missing. A
// non-integer :id is reported as booking_not_found, like any other id the
// caller can't see.
func callerAndBookingID(c *gin.Context) (int64, int64, bool) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return 0, 0, false
	}

	bookingID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpx.Error(c, errBookingNotFound())
		return 0, 0, false
	}

	return userID, bookingID, true
}
