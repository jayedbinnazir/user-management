package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/auth/dto"
	authmw "github.com/jayedbinnazir/user-management/internal/auth/middleware"
	"github.com/jayedbinnazir/user-management/internal/auth/service"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/response"
	"github.com/jayedbinnazir/user-management/pkg/session"
)

type AuthHandler struct {
	service      service.AuthService
	sessionStore *session.Store
}

func NewAuthHandler(svc service.AuthService, sessionStore *session.Store) *AuthHandler {
	return &AuthHandler{service: svc, sessionStore: sessionStore}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}

	user, sess, err := h.service.Register(c.Request.Context(), &req)
	if err != nil {
		c.Error(err)
		return
	}

	h.setSessionCookie(c, sess)
	response.SuccessMsg(c, http.StatusCreated, "registered successfully", dto.SessionResponse{
		SessionID: sess.ID,
		IsGuest:   sess.IsGuest,
		UserID:    sess.UserID,
		Email:     sess.Email,
		Roles:     sess.Roles,
	})
	_ = user
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}

	guestSessionID := h.extractSessionID(c)

	user, sess, err := h.service.Login(c.Request.Context(), &req, guestSessionID)
	if err != nil {
		c.Error(err)
		return
	}

	h.setSessionCookie(c, sess)
	response.SuccessMsg(c, http.StatusOK, "logged in successfully", dto.SessionResponse{
		SessionID: sess.ID,
		IsGuest:   sess.IsGuest,
		UserID:    sess.UserID,
		Email:     sess.Email,
		Roles:     sess.Roles,
	})
	_ = user
}

func (h *AuthHandler) Logout(c *gin.Context) {
	sessionID := h.extractSessionID(c)
	if sessionID == "" {
		response.Error(c, apperrors.BadRequest("no active session"))
		return
	}

	if err := h.service.Logout(c.Request.Context(), sessionID); err != nil {
		c.Error(err)
		return
	}

	h.clearSessionCookie(c)
	response.SuccessMsg(c, http.StatusOK, "logged out successfully", nil)
}

func (h *AuthHandler) GuestSession(c *gin.Context) {
	// Return existing session if already has one
	existing := h.extractSessionID(c)
	if existing != "" {
		sess, _ := h.sessionStore.Get(c.Request.Context(), existing)
		if sess != nil {
			response.Success(c, http.StatusOK, dto.SessionResponse{
				SessionID: sess.ID,
				IsGuest:   sess.IsGuest,
				UserID:    sess.UserID,
				Email:     sess.Email,
				Roles:     sess.Roles,
			})
			return
		}
	}

	sess, err := h.service.CreateGuestSession(c.Request.Context())
	if err != nil {
		c.Error(err)
		return
	}

	h.setSessionCookie(c, sess)
	response.Success(c, http.StatusCreated, dto.SessionResponse{
		SessionID: sess.ID,
		IsGuest:   true,
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	sess := authmw.SessionFrom(c)
	if sess == nil {
		response.Error(c, apperrors.Unauthorized("not authenticated"))
		return
	}
	response.Success(c, http.StatusOK, dto.SessionResponse{
		SessionID: sess.ID,
		IsGuest:   sess.IsGuest,
		UserID:    sess.UserID,
		Email:     sess.Email,
		Roles:     sess.Roles,
	})
}

func (h *AuthHandler) setSessionCookie(c *gin.Context, sess *session.Session) {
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

func (h *AuthHandler) clearSessionCookie(c *gin.Context) {
	cfg := h.sessionStore.Config()
	c.SetCookie(cfg.CookieName, "", -1, "/", cfg.Domain, cfg.Secure, cfg.HTTPOnly)
}

func (h *AuthHandler) extractSessionID(c *gin.Context) string {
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
