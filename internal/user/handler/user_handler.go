package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/user/service"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{service: svc}
}

func (h *UserHandler) List(c *gin.Context) {
	// TODO: implement
}

func (h *UserHandler) GetByID(c *gin.Context) {
	// TODO: implement
}

func (h *UserHandler) Create(c *gin.Context) {
	// TODO: implement
}

func (h *UserHandler) Update(c *gin.Context) {
	// TODO: implement
}

func (h *UserHandler) Delete(c *gin.Context) {
	// TODO: implement
}
