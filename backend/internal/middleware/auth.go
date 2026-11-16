package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"dogwalk/pkg/apperr"
	"dogwalk/pkg/httpx"
	"dogwalk/pkg/jwt"
)

const cookieName = "access_token"

const ContextUserID = "auth_user_id"

// SetAuthCookie writes the signed JWT as an HttpOnly cookie so it's never
// reachable from client-side JS (XSS mitigation). secure should only be false
// for local dev over plain HTTP (COOKIE_SECURE=false).
func SetAuthCookie(c *gin.Context, token string, ttl time.Duration, secure bool) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cookieName, token, int(ttl.Seconds()), "/", "", secure, true)
}

// ClearAuthCookie expires the auth cookie immediately, for logout.
func ClearAuthCookie(c *gin.Context, secure bool) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cookieName, "", -1, "/", "", secure, true)
}

// Auth reads the JWT from the auth cookie, verifies it against secret, and
// stores the user ID on the Gin context. It aborts with 401 if the
// cookie is missing, malformed, expired, or signed with a different secret.
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(cookieName)
		if err != nil || token == "" {
			httpx.Error(c, errUnauthenticated())
			c.Abort()
			return
		}

		claims, err := jwt.Verify(secret, token)
		if err != nil {
			httpx.Error(c, errUnauthenticated())
			c.Abort()
			return
		}

		userID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil {
			httpx.Error(c, errUnauthenticated())
			c.Abort()
			return
		}

		c.Set(ContextUserID, userID)
		c.Next()
	}
}

// UserID returns the authenticated user's ID, set by Auth. ok is false if
// Auth hasn't run on this route.
func UserID(c *gin.Context) (int64, bool) {
	v, ok := c.Get(ContextUserID)
	if !ok {
		return 0, false
	}
	id, ok := v.(int64)
	return id, ok
}

func errUnauthenticated() *apperr.Error {
	return apperr.Unauthorized("unauthenticated", "authentication required")
}
