package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/role/service"
)

type RoleHandler struct {
	service service.RoleService
}

func NewRoleHandler(svc service.RoleService) *RoleHandler {
	return &RoleHandler{service: svc}
}

func (h *RoleHandler) List(c *gin.Context) {
	// TODO: implement
}

func (h *RoleHandler) GetByID(c *gin.Context) {
	// TODO: implement
}

func (h *RoleHandler) Create(c *gin.Context) {
	// TODO: implement
}

func (h *RoleHandler) Update(c *gin.Context) {
	// TODO: implement
}

func (h *RoleHandler) Delete(c *gin.Context) {
	// TODO: implement
}
