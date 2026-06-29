package role

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/role/handler"
	"github.com/jayedbinnazir/user-management/internal/role/repository"
	"github.com/jayedbinnazir/user-management/internal/role/service"
)

func RegisterRoutes(rg *gin.RouterGroup, db *sql.DB) {
	repo := repository.NewPostgresRoleRepository(db)
	svc := service.NewRoleService(repo)
	h := handler.NewRoleHandler(svc)

	roles := rg.Group("/roles")
	{
		roles.GET("", h.List)
		roles.POST("", h.Create)
		roles.GET("/:id", h.GetByID)
		roles.PATCH("/:id", h.Update)
		roles.DELETE("/:id", h.Delete)
	}
}
