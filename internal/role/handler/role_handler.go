package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/role/dto"
	"github.com/jayedbinnazir/user-management/internal/role/service"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/response"
)

type RoleHandler struct {
	service service.RoleService
}

func NewRoleHandler(svc service.RoleService) *RoleHandler {
	return &RoleHandler{service: svc}
}

func (h *RoleHandler) List(c *gin.Context) {
	var q dto.ListRolesQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.Error(err)
		return
	}
	if q.Limit == 0 {
		q.Limit = 20
	}

	roles, total, err := h.service.List(c.Request.Context(), q.Limit, q.Offset)
	if err != nil {
		c.Error(err)
		return
	}

	items := make([]dto.RoleResponse, 0, len(roles))
	for _, r := range roles {
		items = append(items, dto.ToRoleResponse(r))
	}

	response.Success(c, http.StatusOK, dto.ListRolesResponse{
		Data:   items,
		Total:  total,
		Limit:  q.Limit,
		Offset: q.Offset,
	})
}

func (h *RoleHandler) GetByID(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		response.Error(c, apperrors.BadRequest("invalid role id"))
		return
	}

	role, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, http.StatusOK, dto.ToRoleResponse(role))
}

func (h *RoleHandler) Create(c *gin.Context) {
	var req dto.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}

	role, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		c.Error(err)
		return
	}

	response.SuccessMsg(c, http.StatusCreated, "role created", dto.ToRoleResponse(role))
}

func (h *RoleHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		response.Error(c, apperrors.BadRequest("invalid role id"))
		return
	}

	var req dto.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}

	role, err := h.service.Update(c.Request.Context(), id, &req)
	if err != nil {
		c.Error(err)
		return
	}

	response.SuccessMsg(c, http.StatusOK, "role updated", dto.ToRoleResponse(role))
}

func (h *RoleHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		response.Error(c, apperrors.BadRequest("invalid role id"))
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.Error(err)
		return
	}

	response.SuccessMsg(c, http.StatusOK, "role deleted", nil)
}

func parseID(c *gin.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}
