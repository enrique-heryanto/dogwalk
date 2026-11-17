package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

// DetachedDeadline lets the handler finish after the client disconnects, for
// at most d. A transaction that calls the payment provider must not roll back
// after the provider already moved the money.
func DetachedDeadline(d time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), d)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
