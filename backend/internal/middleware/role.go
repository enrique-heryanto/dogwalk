package middleware

import (
	"github.com/gin-gonic/gin"

	"dogwalk/pkg/apperr"
	"dogwalk/pkg/httpx"
)

// Role values as stored in users.role and carried in the JWT.
const (
	RolePetOwner = "pet-owner"
	RoleWalker   = "walker"
)

// RequireRole aborts with 403 unless the authenticated user has role. It must
// run after Auth, which is what puts the role on the context.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if got, ok := Role(c); !ok || got != role {
			httpx.Error(c, apperr.Forbidden("forbidden_role", "this action is not available for your account type"))
			c.Abort()
			return
		}
		c.Next()
	}
}
