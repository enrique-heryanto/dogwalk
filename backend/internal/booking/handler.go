package booking

import (
	"context"
	"errors"
	"io"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/apperr"
	"dogwalk/pkg/httpx"
	"dogwalk/pkg/imageupload"
	"dogwalk/pkg/pagination"
)

// maxPhotoBytes caps POST /bookings/:id/end's whole multipart body (photo
// plus reason), applied by middleware.MaxBodySize before anything parses it.
// The app shrinks photos to a few hundred KB before sending them.
const maxPhotoBytes = 5 << 20

// refundDeadline bounds the routes that can refund. They outlive the client
// so a disconnect can't roll back a refund Stripe already sent.
const refundDeadline = 30 * time.Second

type BookingService interface {
	Create(ctx context.Context, params CreateParams) (Booking, string, error)
	Pay(ctx context.Context, ownerID, bookingID int64) (Booking, string, error)
	Accept(ctx context.Context, walkerID, bookingID int64) (Booking, error)
	Reject(ctx context.Context, walkerID, bookingID int64) (Booking, error)
	Start(ctx context.Context, params StartParams) (Booking, error)
	ReportOwnerMissing(ctx context.Context, walkerID, bookingID int64) (Booking, error)
	End(ctx context.Context, params EndParams) (Booking, error)
	Cancel(ctx context.Context, params CancelParams) (Booking, error)
	Get(ctx context.Context, userID, bookingID int64) (ListedBooking, error)
	ListActive(ctx context.Context, userID int64) ([]ListedBooking, error)
	ListPast(ctx context.Context, params ListPastParams) (Page, error)
}

type Handler struct {
	service BookingService
}

func NewHandler(service BookingService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group. There are no roles: any
// account can book (as owner) and, with a walker profile, be booked (as
// walker). Who may act on a booking is decided by which side of it they're
// on - pay by its owner, accept/reject/start/end and owner-missing by its
// walker, cancel by either - and anyone else gets booking_not_found.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/bookings", h.Create)
	rg.GET("/bookings", h.List)
	rg.GET("/bookings/past", h.ListPast)
	rg.GET("/bookings/:id", h.Get)
	rg.POST("/bookings/:id/pay", h.Pay)
	rg.POST("/bookings/:id/cancel", middleware.DetachedDeadline(refundDeadline), h.Cancel)
	rg.POST("/bookings/:id/accept", h.Accept)
	rg.POST("/bookings/:id/reject", middleware.DetachedDeadline(refundDeadline), h.Reject)
	rg.POST("/bookings/:id/start", h.Start)
	rg.POST("/bookings/:id/owner-missing", h.ReportOwnerMissing)
	rg.POST("/bookings/:id/end", middleware.MaxBodySize(maxPhotoBytes), middleware.DetachedDeadline(refundDeadline), h.End)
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

	// Only the active ones (see Service.ListActive), unpaged; the rest are
	// GET /bookings/past. Both sides at once, never filtered by role: any
	// account can be owner on one booking and walker on another. Clients tell
	// them apart by owner_id and walker_id.
	bookings, err := h.service.ListActive(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingListResponse(bookings, userID))
}

// ListPast pages the caller's finished bookings, latest walk first. before
// is the previous page's next_cursor, passed back untouched.
func (h *Handler) ListPast(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var q ListPastBookingsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		httpx.Error(c, httpx.ResolveBindError(q, err))
		return
	}

	before, err := pagination.Decode(q.Before)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	page, err := h.service.ListPast(c.Request.Context(), ListPastParams{UserID: userID, Before: before, Limit: q.Limit})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingPageResponse(page, userID))
}

func (h *Handler) Get(c *gin.Context) {
	userID, bookingID, ok := callerAndBookingID(c)
	if !ok {
		return
	}

	b, err := h.service.Get(c.Request.Context(), userID, bookingID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingListItemResponse(b, userID))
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

// Cancel serves both sides; the service decides which one the caller is. The
// body ({"reason"}) is optional, so an empty one isn't an error.
func (h *Handler) Cancel(c *gin.Context) {
	userID, bookingID, ok := callerAndBookingID(c)
	if !ok {
		return
	}

	var req CancelBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	b, err := h.service.Cancel(c.Request.Context(), CancelParams{
		UserID:    userID,
		BookingID: bookingID,
		Reason:    req.Reason,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingResponse(b, partyOf(b, userID)))
}

func (h *Handler) Accept(c *gin.Context) {
	h.transition(c, PartyWalker, h.service.Accept)
}

func (h *Handler) Reject(c *gin.Context) {
	h.transition(c, PartyWalker, h.service.Reject)
}

// Start isn't a transition() route: it carries the start code in its body.
func (h *Handler) Start(c *gin.Context) {
	walkerID, bookingID, ok := callerAndBookingID(c)
	if !ok {
		return
	}

	var req StartBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	b, err := h.service.Start(c.Request.Context(), StartParams{
		WalkerID:  walkerID,
		BookingID: bookingID,
		StartCode: req.StartCode,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingResponse(b, PartyWalker))
}

// ReportOwnerMissing is the walker's "I'm here, owner isn't". No body.
func (h *Handler) ReportOwnerMissing(c *gin.Context) {
	walkerID, bookingID, ok := callerAndBookingID(c)
	if !ok {
		return
	}

	b, err := h.service.ReportOwnerMissing(c.Request.Context(), walkerID, bookingID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingResponse(b, PartyWalker))
}

// End is multipart: the "photo" file and early_end_reason (required only
// for a walk ending early, which the service decides). The
// file is read first, so an oversized body is reported as photo_too_large
// rather than as a malformed form.
func (h *Handler) End(c *gin.Context) {
	walkerID, bookingID, ok := callerAndBookingID(c)
	if !ok {
		return
	}

	fh, err := c.FormFile(photoFormField)
	if err != nil {
		httpx.Error(c, imageupload.ResolveFormFileError(photoFormField, maxPhotoBytes, err))
		return
	}

	var req EndBookingRequest
	if err := c.ShouldBind(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	f, err := fh.Open()
	if err != nil {
		httpx.Error(c, apperr.Internal("photo_read_failed", "could not read the uploaded file", err))
		return
	}
	defer f.Close()

	b, err := h.service.End(c.Request.Context(), EndParams{
		WalkerID:       walkerID,
		BookingID:      bookingID,
		Photo:          f,
		EarlyEndReason: req.EarlyEndReason,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newBookingResponse(b, PartyWalker))
}

// transition runs a body-less state change on the caller's booking. party is
// fixed per route: the service only finds the booking when the caller is on
// that side of it, so the response is always shown from their side.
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
