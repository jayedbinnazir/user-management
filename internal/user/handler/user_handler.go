package handler

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	authmw "github.com/jayedbinnazir/user-management/internal/auth/middleware"
	"github.com/jayedbinnazir/user-management/internal/user/dto"
	"github.com/jayedbinnazir/user-management/internal/user/service"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/response"
	"github.com/jayedbinnazir/user-management/pkg/storage"
)

type UserHandler struct {
	service service.UserService
	storage storage.Storage
}

func NewUserHandler(svc service.UserService, stor storage.Storage) *UserHandler {
	return &UserHandler{service: svc, storage: stor}
}

func parseUserID(c *gin.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}

func (h *UserHandler) List(c *gin.Context) {
	var q dto.ListUsersQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.Error(err)
		return
	}

	users, total, err := h.service.List(c.Request.Context(), &q)
	if err != nil {
		c.Error(err)
		return
	}

	limit := q.Limit
	if limit == 0 {
		limit = 20
	}

	items := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		items = append(items, dto.ToUserResponse(u))
	}

	response.Success(c, http.StatusOK, dto.ListUsersResponse{
		Data:   items,
		Total:  total,
		Limit:  limit,
		Offset: q.Offset,
	})
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := parseUserID(c)
	if err != nil {
		response.Error(c, apperrors.BadRequest("invalid user id"))
		return
	}

	u, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	response.Success(c, http.StatusOK, dto.ToUserResponse(u))
}

func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}

	u, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		c.Error(err)
		return
	}

	response.SuccessMsg(c, http.StatusCreated, "user created", dto.ToUserResponse(u))
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := parseUserID(c)
	if err != nil {
		response.Error(c, apperrors.BadRequest("invalid user id"))
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(err)
		return
	}

	u, err := h.service.Update(c.Request.Context(), id, &req)
	if err != nil {
		c.Error(err)
		return
	}

	response.SuccessMsg(c, http.StatusOK, "user updated", dto.ToUserResponse(u))
}

func (h *UserHandler) Delete(c *gin.Context) {
	id, err := parseUserID(c)
	if err != nil {
		response.Error(c, apperrors.BadRequest("invalid user id"))
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.Error(err)
		return
	}

	response.SuccessMsg(c, http.StatusOK, "user deleted", nil)
}

// UploadAvatar stores a new avatar without removing previous ones (full history kept).
func (h *UserHandler) UploadAvatar(c *gin.Context) {
	sess := authmw.SessionFrom(c)
	if sess == nil || sess.UserID == nil {
		response.Error(c, apperrors.Unauthorized("authentication required"))
		return
	}

	paramID, err := parseUserID(c)
	if err != nil {
		response.Error(c, apperrors.BadRequest("invalid user id"))
		return
	}

	if *sess.UserID != paramID && !sess.HasRole("admin") && !sess.HasRole("super_admin") {
		response.Error(c, apperrors.Forbidden("access denied"))
		return
	}

	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		response.Error(c, apperrors.BadRequest("avatar file required"))
		return
	}
	defer file.Close()

	const maxSize = 5 << 20 // 5 MB
	if header.Size > maxSize {
		response.Error(c, apperrors.BadRequest("file size must not exceed 5 MB"))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".webp": "image/webp",
	}
	contentType, ok := allowed[ext]
	if !ok {
		response.Error(c, apperrors.BadRequest("only jpg, png, webp images are allowed"))
		return
	}

	key := fmt.Sprintf("%d/profile_pictures/%d%s", paramID, time.Now().UnixNano(), ext)

	u, err := h.service.UpdateAvatar(c.Request.Context(), paramID, key, file, header.Size, contentType)
	if err != nil {
		c.Error(err)
		return
	}

	response.SuccessMsg(c, http.StatusOK, "avatar updated", dto.ToUserResponse(u))
}

func (h *UserHandler) AvatarHistory(c *gin.Context) {
	id, err := parseUserID(c)
	if err != nil {
		response.Error(c, apperrors.BadRequest("invalid user id"))
		return
	}

	pics, err := h.service.GetAvatarHistory(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	items := make([]dto.ProfilePictureResponse, 0, len(pics))
	for _, p := range pics {
		items = append(items, dto.ToProfilePictureResponse(p))
	}

	response.Success(c, http.StatusOK, items)
}
