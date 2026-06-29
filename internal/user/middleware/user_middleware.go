package middleware

import "github.com/gin-gonic/gin"

// SelfOrAdmin allows the request only if the authenticated user is accessing
// their own resource or has an admin role. Depends on JWTAuth having run first.
func SelfOrAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: read claims from context, compare with :id param
		c.Next()
	}
}
