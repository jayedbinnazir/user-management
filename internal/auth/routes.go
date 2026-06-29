package auth

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/auth/handler"
	"github.com/jayedbinnazir/user-management/internal/auth/repository"
	"github.com/jayedbinnazir/user-management/internal/auth/service"
)

func RegisterRoutes(rg *gin.RouterGroup, db *sql.DB, jwtSecret, jwtExpiry string) {
	repo := repository.NewPostgresAuthRepository(db)
	svc := service.NewAuthService(repo, jwtSecret, jwtExpiry)
	h := handler.NewAuthHandler(svc)

	auth := rg.Group("/auth")
	{
		auth.POST("/login", h.Login)
		auth.POST("/refresh", h.Refresh)
		auth.POST("/logout", h.Logout)
	}
}
