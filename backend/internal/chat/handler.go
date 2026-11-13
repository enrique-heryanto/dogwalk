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
)

// maxSendBytes caps POST /bookings/:id/messages' whole multipart body (photo
// plus text), applied by middleware.MaxBodySize before anything parses it.
const maxSendBytes = 5 << 20

type ChatService interface {
	Send(ctx context.Context, params SendParams) (Message, error)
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
