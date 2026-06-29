package user

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	authmw "github.com/jayedbinnazir/user-management/internal/auth/middleware"
	"github.com/jayedbinnazir/user-management/internal/user/handler"
	usermw "github.com/jayedbinnazir/user-management/internal/user/middleware"
	"github.com/jayedbinnazir/user-management/internal/user/repository"
	"github.com/jayedbinnazir/user-management/internal/user/service"
	"github.com/jayedbinnazir/user-management/pkg/session"
	"github.com/jayedbinnazir/user-management/pkg/storage"
)

func RegisterRoutes(rg *gin.RouterGroup, db *sql.DB, _ *session.Store, stor storage.Storage) {
	repo := repository.NewPostgresUserRepository(db)
	svc := service.NewUserService(repo, stor)
	h := handler.NewUserHandler(svc, stor)

	users := rg.Group("/users")
	{
		// Public
		users.GET("/:id", h.GetByID)
		users.GET("/:id/avatars", h.AvatarHistory)

		// Admin only
		users.GET("", authmw.RequireRole("admin", "super_admin"), h.List)
		users.POST("", authmw.RequireRole("admin", "super_admin"), h.Create)
		users.DELETE("/:id", authmw.RequireRole("admin", "super_admin"), h.Delete)

		// Self or admin
		users.PATCH("/:id", authmw.RequireAuth, usermw.SelfOrAdmin(), h.Update)
		users.PUT("/:id/avatar", authmw.RequireAuth, usermw.SelfOrAdmin(), h.UploadAvatar)
	}
}
