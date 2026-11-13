package realtime

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
)

type fakeSubscriber struct {
	events       chan Event
	userID       int64
	unsubscribed bool
}

func (f *fakeSubscriber) Subscribe(userID int64) (<-chan Event, func()) {
	f.userID = userID
	return f.events, func() { f.unsubscribed = true }
}

func TestStreamWritesEventsAsSSE(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sub := &fakeSubscriber{events: make(chan Event, 1)}
	sub.events <- Event{UserID: 7, Type: "chat.message", Data: json.RawMessage(`{"booking_id":1}`)}
	close(sub.events) // the stream ends like a connection the hub dropped

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
	c.Set(middleware.ContextUserID, int64(7))

	NewHandler(sub).Stream(c)

	if sub.userID != 7 || !sub.unsubscribed {
		t.Errorf("subscribed as %d, unsubscribed=%v", sub.userID, sub.unsubscribed)
	}
	if got := w.Header().Get("Content-Type"); got != "text/event-stream;charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := w.Header().Get("X-Accel-Buffering"); got != "no" {
		t.Errorf("X-Accel-Buffering = %q", got)
	}
	want := ": connected\n\nevent:chat.message\ndata:{\"booking_id\":1}\n\n"
	if w.Body.String() != want {
		t.Errorf("body = %q, want %q", w.Body.String(), want)
	}
}

func TestStreamWithoutUserIs401(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)

	NewHandler(&fakeSubscriber{}).Stream(c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}
