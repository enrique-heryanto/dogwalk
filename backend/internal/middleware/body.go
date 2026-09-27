package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// MaxBodySize caps how much of the request body handlers downstream can read.
// Reading past limit fails with *http.MaxBytesError instead of buffering the
// rest, so an oversized upload costs at most limit+1 bytes no matter what
// Content-Length claims: a client can't lie its way past this, and a body sent
// with no declared length at all is capped just the same.
//
// It deliberately doesn't write the error response itself. The read fails
// inside whichever handler consumes the body, and each domain reports it with
// its own code (see resolveFormFileError in internal/user). A handler that
// reads the body must map *http.MaxBytesError, or httpx.Error falls back to a
// generic 500.
//
// Don't stack these. MaxBytesReader wraps the body, so putting a wider limit
// on a route that already has a narrower one leaves the narrower one in force
// — the inner reader still stops first. Apply it per route rather than
// globally with per-route overrides.
func MaxBodySize(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}
