package chat

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/apperr"
	"dogwalk/pkg/httpx"
	"dogwalk/pkg/imageupload"
	"dogwalk/pkg/pagination"
)

// maxSendBytes caps POST /bookings/:id/messages' whole multipart body (photo
// plus text), applied by middleware.MaxBodySize before anything parses it.
const maxSendBytes = 5 << 20

type ChatService interface {
	Send(ctx context.Context, params SendParams) (Message, error)
	List(ctx context.Context, params ListParams) (Page, error)
	UnreadCount(ctx context.Context, userID int64) (int, error)
	ListMessages(ctx context.Context, params ListMessagesParams) (MessagePage, error)
	MarkRead(ctx context.Context, params MarkReadParams) error
}

type Handler struct {
	service ChatService
}

func NewHandler(service ChatService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes expects an authenticated group. Either party of a booking
// can send; the service finds the booking only when the caller is one.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/bookings/:id/messages", middleware.MaxBodySize(maxSendBytes), h.Send)
	rg.GET("/bookings/:id/messages", h.ListMessages)
	rg.POST("/bookings/:id/messages/read", h.MarkRead)
	rg.GET("/chats", h.List)
	rg.GET("/chats/unread", h.Unread)
}

// MarkRead marks the other party's messages up to up_to as read by the
// caller.
func (h *Handler) MarkRead(c *gin.Context) {
	userID, ok := middleware.UserID(c)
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

	var req MarkReadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	if err := h.service.MarkRead(c.Request.Context(), MarkReadParams{
		BookingID: bookingID,
		UserID:    userID,
		UpTo:      req.UpTo,
	}); err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.NoContent(c)
}

// List pages the caller's open chats, latest activity first. before is the
// previous page's next_cursor, passed back untouched.
func (h *Handler) List(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	var q ListChatsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		httpx.Error(c, httpx.ResolveBindError(q, err))
		return
	}

	before, err := pagination.Decode(q.Before)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	page, err := h.service.List(c.Request.Context(), ListParams{UserID: userID, Before: before, Limit: q.Limit})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newChatPageResponse(page))
}

// Unread is the caller's unread message total across their open chats.
func (h *Handler) Unread(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	n, err := h.service.UnreadCount(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, UnreadResponse{Count: n})
}

// ListMessages pages a booking's thread, newest first. before is the
// previous page's next_cursor.
func (h *Handler) ListMessages(c *gin.Context) {
	userID, ok := middleware.UserID(c)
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

	var q ListMessagesQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		httpx.Error(c, httpx.ResolveBindError(q, err))
		return
	}

	page, err := h.service.ListMessages(c.Request.Context(), ListMessagesParams{
		BookingID: bookingID,
		UserID:    userID,
		Before:    q.Before,
		Limit:     q.Limit,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.OK(c, newMessagePageResponse(page))
}

// Send is multipart: body (text) and/or the "photo" file. The file is read
// first, so an oversized body is reported as photo_too_large rather than as
// a malformed form; a missing file just means a text-only message.
func (h *Handler) Send(c *gin.Context) {
	senderID, ok := middleware.UserID(c)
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

	var photo io.Reader
	fh, err := c.FormFile(photoFormField)
	switch {
	case errors.Is(err, http.ErrMissingFile):
	case err != nil:
		httpx.Error(c, imageupload.ResolveFormFileError(photoFormField, maxSendBytes, err))
		return
	default:
		f, err := fh.Open()
		if err != nil {
			httpx.Error(c, apperr.Internal("photo_read_failed", "could not read the uploaded file", err))
			return
		}
		defer f.Close()
		photo = f
	}

	var req SendMessageRequest
	if err := c.ShouldBind(&req); err != nil {
		httpx.Error(c, httpx.ResolveBindError(req, err))
		return
	}

	m, err := h.service.Send(c.Request.Context(), SendParams{
		BookingID: bookingID,
		SenderID:  senderID,
		Body:      req.Body,
		Photo:     photo,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}

	httpx.Created(c, newMessageResponse(m))
}
