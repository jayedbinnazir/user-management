package role

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	authmw "github.com/jayedbinnazir/user-management/internal/auth/middleware"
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
		roles.GET("",     h.List)
		roles.GET("/:id", h.GetByID)
		roles.POST("",    authmw.RequireRole("super_admin"), h.Create)
		roles.PATCH("/:id", authmw.RequireRole("super_admin"), h.Update)
		roles.DELETE("/:id", authmw.RequireRole("super_admin"), h.Delete)
	}
}
