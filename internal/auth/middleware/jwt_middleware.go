package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/response"
	"github.com/jayedbinnazir/user-management/pkg/session"
)

const sessionKey = "session"

// SessionFrom retrieves the session stored by LoadSession middleware.
func SessionFrom(c *gin.Context) *session.Session {
	v, exists := c.Get(sessionKey)
	if !exists {
		return nil
	}
	sess, _ := v.(*session.Session)
	return sess
}

// LoadSession extracts the session ID from cookie or Authorization: Bearer header,
// loads it from Redis, and stores it in the Gin context. No session = nil in context.
// This runs on every request — even unauthenticated ones.
func LoadSession(store *session.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := extractID(c, store.Config().CookieName)
		if id != "" {
			sess, _ := store.Get(c.Request.Context(), id)
			if sess != nil {
				c.Set(sessionKey, sess)
			}
		}
		c.Next()
	}
}

// RequireAuth aborts with 401 if there is no authenticated (non-guest) session.
func RequireAuth(c *gin.Context) {
	sess := SessionFrom(c)
	if sess == nil || sess.IsGuest || sess.UserID == nil {
		response.Error(c, apperrors.Unauthorized("authentication required"))
		c.Abort()
		return
	}
	c.Next()
}

// RequireRole aborts with 403 if the session does not carry one of the given roles.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sess := SessionFrom(c)
		if sess == nil || sess.IsGuest {
			response.Error(c, apperrors.Unauthorized("authentication required"))
			c.Abort()
			return
		}
		for _, required := range roles {
			if sess.HasRole(required) {
				c.Next()
				return
			}
		}
		response.Error(c, apperrors.Forbidden("insufficient permissions"))
		c.Abort()
	}
}

func extractID(c *gin.Context, cookieName string) string {
	if id, err := c.Cookie(cookieName); err == nil && id != "" {
		return id
	}
	bearer := c.GetHeader("Authorization")
	if strings.HasPrefix(bearer, "Bearer ") {
		return bearer[7:]
	}
	return ""
}
