package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jayedbinnazir/user-management/internal/auth"
	"github.com/jayedbinnazir/user-management/internal/config"
	"github.com/jayedbinnazir/user-management/internal/middleware"
	"github.com/jayedbinnazir/user-management/internal/role"
	"github.com/jayedbinnazir/user-management/internal/user"
	"github.com/jayedbinnazir/user-management/pkg/database"

	_ "github.com/lib/pq"
)

type Server struct {
	cfg *config.Config
	db  *sql.DB
}

func NewServer(cfg *config.Config, db *sql.DB) *Server {
	return &Server{
		cfg: cfg,
		db:  db,
	}
}

func (s *Server) setupRouter() *gin.Engine {
	if os.Getenv("APP_ENV") == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	router.Use(
		gin.Logger(),
		gin.Recovery(),
		middleware.ErrorHandler(),
	)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"env":    os.Getenv("APP_ENV"),
		})
	})

	api := router.Group("/api/v1")

	auth.RegisterRoutes(api, s.db, s.cfg.JWT.Secret, s.cfg.JWT.Expires)
	role.RegisterRoutes(api, s.db)
	user.RegisterRoutes(api, s.db)

	return router
}

func (s *Server) newHTTPServer(router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:         fmt.Sprintf(":%s", s.cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func (s *Server) Start() error {
	router := s.setupRouter()
	httpServer := s.newHTTPServer(router)

	go func() {
		log.Printf("Server listening on %s", httpServer.Addr)

		if err := httpServer.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe: %v", err)
		}
	}()

	return s.gracefulShutdown(httpServer)
}

func (s *Server) gracefulShutdown(server *http.Server) error {
	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	return server.Shutdown(ctx)
}

func main() {
	cfg, err := config.ConfigLoader()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := database.ConnectDb(&database.DatabaseConfig{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		Name:     cfg.Database.Name,
		DbSsl:    cfg.Database.DbSsl,
	})
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	server := NewServer(cfg, db)

	if err := server.Start(); err != nil {
		log.Fatalf("server: %v", err)
	}
}
