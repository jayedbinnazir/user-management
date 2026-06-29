package user

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/user/handler"
	"github.com/jayedbinnazir/user-management/internal/user/repository"
	"github.com/jayedbinnazir/user-management/internal/user/service"
)

func RegisterRoutes(rg *gin.RouterGroup, db *sql.DB) {
	repo := repository.NewPostgresUserRepository(db)
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	users := rg.Group("/users")
	{
		users.GET("", h.List)
		users.POST("", h.Create)
		users.GET("/:id", h.GetByID)
		users.PATCH("/:id", h.Update)
		users.DELETE("/:id", h.Delete)
	}
}
