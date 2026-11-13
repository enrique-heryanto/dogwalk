package realtime

import (
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
	"dogwalk/pkg/httpx"
)

// heartbeatInterval keeps idle streams under proxy and load balancer idle
// cutoffs (commonly 60s).
const heartbeatInterval = 25 * time.Second

// Subscriber hands out a feed of one user's events. unsubscribe must be
// called when the connection ends.
type Subscriber interface {
	Subscribe(userID int64) (events <-chan Event, unsubscribe func())
}

type Handler struct {
	sub Subscriber
}

func NewHandler(sub Subscriber) *Handler {
	return &Handler{sub: sub}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/events", h.Stream)
}

// Stream holds the request open and writes the caller's events as SSE until
// the client disconnects or the hub drops the connection for falling behind.
func (h *Handler) Stream(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		httpx.Error(c, errUnauthenticated())
		return
	}

	events, unsubscribe := h.sub.Subscribe(userID)
	defer unsubscribe()

	header := c.Writer.Header()
	header.Set("Content-Type", "text/event-stream;charset=utf-8") // what gin's SSE renderer sets per event
	header.Set("Cache-Control", "no-cache")
	// Turns off nginx response buffering for this response only.
	header.Set("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	// Send something right away so the browser's EventSource fires onopen.
	io.WriteString(c.Writer, ": connected\n\n")
	c.Writer.Flush()

	heartbeat := time.NewTicker(heartbeatInterval)
	defer heartbeat.Stop()
	ctx := c.Request.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-events:
			if !ok {
				return // dropped for falling behind; the browser reconnects and refetches
			}
			c.SSEvent(ev.Type, ev.Data)
		case <-heartbeat.C:
			io.WriteString(c.Writer, ": ping\n\n")
		}
		c.Writer.Flush()
	}
}
