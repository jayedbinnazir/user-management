package auth

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	authdomain "github.com/jayedbinnazir/user-management/internal/auth/domain"
	"github.com/jayedbinnazir/user-management/internal/auth/handler"
	authmw "github.com/jayedbinnazir/user-management/internal/auth/middleware"
	"github.com/jayedbinnazir/user-management/internal/auth/repository"
	"github.com/jayedbinnazir/user-management/internal/auth/service"
	"github.com/jayedbinnazir/user-management/internal/config"
	"github.com/jayedbinnazir/user-management/pkg/session"
)

func RegisterRoutes(rg *gin.RouterGroup, db *sql.DB, cfg *config.Config, sessionStore *session.Store) {
	repo := repository.NewPostgresAuthRepository(db)
	authSvc := service.NewAuthService(repo, sessionStore)
	oauthSvc := service.NewOAuthService(repo, sessionStore, &cfg.OAuth)

	authHandler := handler.NewAuthHandler(authSvc, sessionStore)
	oauthHandler := handler.NewOAuthHandler(oauthSvc, sessionStore)

	auth := rg.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", authHandler.Logout)
		auth.POST("/guest", authHandler.GuestSession)
		auth.GET("/me", authmw.RequireAuth, authHandler.Me)
	}

	oauth := rg.Group("/auth/oauth")
	{
		oauth.GET("/google",            oauthHandler.Initiate(authdomain.ProviderGoogle))
		oauth.GET("/google/callback",   oauthHandler.Callback(authdomain.ProviderGoogle))
		oauth.GET("/facebook",          oauthHandler.Initiate(authdomain.ProviderFacebook))
		oauth.GET("/facebook/callback", oauthHandler.Callback(authdomain.ProviderFacebook))
		oauth.GET("/instagram",          oauthHandler.Initiate(authdomain.ProviderInstagram))
		oauth.GET("/instagram/callback", oauthHandler.Callback(authdomain.ProviderInstagram))
	}
}
