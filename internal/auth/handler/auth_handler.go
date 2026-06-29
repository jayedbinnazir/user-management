package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/auth/service"
)

type AuthHandler struct {
	service service.AuthService
}

func NewAuthHandler(svc service.AuthService) *AuthHandler {
	return &AuthHandler{service: svc}
}

func (h *AuthHandler) Login(c *gin.Context) {
	// TODO: implement
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	// TODO: implement
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// TODO: implement
}
