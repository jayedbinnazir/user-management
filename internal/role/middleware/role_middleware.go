package middleware

import "github.com/gin-gonic/gin"

// RequireRole returns a middleware that checks the authenticated user has one
// of the allowed role names. Depends on the JWT middleware having run first
// and stored claims in the context.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: read role from context (set by auth/middleware.JWTAuth)
		// and abort with 403 if not in the allowed list
		c.Next()
	}
}
