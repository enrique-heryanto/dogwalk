package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestDetachedDeadline(t *testing.T) {
	gin.SetMode(gin.TestMode)
	clientCtx, disconnect := context.WithCancel(context.Background())
	var hasDeadline, cancelled bool

	r := gin.New()
	r.GET("/x", DetachedDeadline(time.Minute), func(c *gin.Context) {
		ctx := c.Request.Context()
		_, hasDeadline = ctx.Deadline()
		disconnect()
		cancelled = ctx.Err() != nil
	})
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(clientCtx, http.MethodGet, "/x", nil))

	if !hasDeadline {
		t.Error("context has no deadline")
	}
	if cancelled {
		t.Error("client disconnect cancelled the handler's context")
	}
}
