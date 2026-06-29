package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"
	authmw "github.com/jayedbinnazir/user-management/internal/auth/middleware"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/response"
)

// SelfOrAdmin allows the request only if the authenticated user is accessing
// their own resource (matching :id param) or holds admin/super_admin role.
func SelfOrAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		sess := authmw.SessionFrom(c)
		if sess == nil || sess.UserID == nil {
			response.Error(c, apperrors.Unauthorized("authentication required"))
			c.Abort()
			return
		}

		if sess.HasRole("admin") || sess.HasRole("super_admin") {
			c.Next()
			return
		}

		paramID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || *sess.UserID != paramID {
			response.Error(c, apperrors.Forbidden("access denied"))
			c.Abort()
			return
		}

		c.Next()
	}
}
