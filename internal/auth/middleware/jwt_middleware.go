package middleware

import (
	"github.com/gin-gonic/gin"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/response"
)

// ClaimsKey is the context key under which parsed JWT claims are stored.
const ClaimsKey = "claims"

// JWTAuth validates the Bearer token in the Authorization header and stores
// the parsed claims in the Gin context under ClaimsKey.
// Other feature middlewares (e.g. SelfOrAdmin) read from that key.
func JWTAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: parse Authorization header, validate JWT with jwtSecret,
		// store claims in c.Set(ClaimsKey, claims), then c.Next()
		_ = jwtSecret

		// Placeholder — replace with real validation
		token := c.GetHeader("Authorization")
		if token == "" {
			response.Error(c, apperrors.Unauthorized("authorization header required"))
			c.Abort()
			return
		}

		c.Next()
	}
}
