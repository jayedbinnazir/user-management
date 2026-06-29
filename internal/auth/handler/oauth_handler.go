package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	authdomain "github.com/jayedbinnazir/user-management/internal/auth/domain"
	"github.com/jayedbinnazir/user-management/internal/auth/service"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/response"
	"github.com/jayedbinnazir/user-management/pkg/session"
)

type OAuthHandler struct {
	oauthService service.OAuthService
	sessionStore *session.Store
}

func NewOAuthHandler(svc service.OAuthService, sessionStore *session.Store) *OAuthHandler {
	return &OAuthHandler{oauthService: svc, sessionStore: sessionStore}
}

func (h *OAuthHandler) Initiate(provider authdomain.OAuthProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		authURL, _, err := h.oauthService.GetAuthURL(c.Request.Context(), provider)
		if err != nil {
			c.Error(err)
			return
		}
		c.Redirect(http.StatusTemporaryRedirect, authURL)
	}
}

func (h *OAuthHandler) Callback(provider authdomain.OAuthProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		state := c.Query("state")

		if code == "" || state == "" {
			response.Error(c, apperrors.BadRequest("missing code or state"))
			return
		}

		guestSessionID := h.extractSessionID(c)

		_, sess, err := h.oauthService.HandleCallback(c.Request.Context(), provider, code, state, guestSessionID)
		if err != nil {
			c.Error(err)
			return
		}

		h.setSessionCookie(c, sess)

		// Redirect to frontend — in production replace with your frontend URL
		c.Redirect(http.StatusTemporaryRedirect, "/?auth=success")
	}
}

func (h *OAuthHandler) setSessionCookie(c *gin.Context, sess *session.Session) {
	cfg := h.sessionStore.Config()
	sameSite := http.SameSiteLaxMode
	switch cfg.SameSite {
	case "strict":
		sameSite = http.SameSiteStrictMode
	case "none":
		sameSite = http.SameSiteNoneMode
	}
	c.SetSameSite(sameSite)
	c.SetCookie(cfg.CookieName, sess.ID, cfg.MaxAge, "/", cfg.Domain, cfg.Secure, cfg.HTTPOnly)
}

func (h *OAuthHandler) extractSessionID(c *gin.Context) string {
	cfg := h.sessionStore.Config()
	if id, err := c.Cookie(cfg.CookieName); err == nil && id != "" {
		return id
	}
	bearer := c.GetHeader("Authorization")
	if len(bearer) > 7 && bearer[:7] == "Bearer " {
		return bearer[7:]
	}
	return ""
}
