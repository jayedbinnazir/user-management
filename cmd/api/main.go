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
	authmw "github.com/jayedbinnazir/user-management/internal/auth/middleware"
	"github.com/jayedbinnazir/user-management/internal/config"
	"github.com/jayedbinnazir/user-management/internal/middleware"
	"github.com/jayedbinnazir/user-management/internal/role"
	"github.com/jayedbinnazir/user-management/internal/user"
	"github.com/jayedbinnazir/user-management/pkg/database"
	"github.com/jayedbinnazir/user-management/pkg/session"
	"github.com/jayedbinnazir/user-management/pkg/storage"
	"github.com/jayedbinnazir/user-management/pkg/store"

	_ "github.com/lib/pq"
)

type Server struct {
	cfg          *config.Config
	db           *sql.DB
	sessionStore *session.Store
	storage      storage.Storage
}

func NewServer(cfg *config.Config, db *sql.DB, sessionStore *session.Store, stor storage.Storage) *Server {
	return &Server{cfg: cfg, db: db, sessionStore: sessionStore, storage: stor}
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
		authmw.LoadSession(s.sessionStore), // loads session on every request
	)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "env": os.Getenv("APP_ENV")})
	})

	// Serve local uploads (switched to nginx in production)
	router.Static("/uploads", s.cfg.Storage.Local.BasePath)

	api := router.Group("/api/v1")
	auth.RegisterRoutes(api, s.db, s.cfg, s.sessionStore)
	role.RegisterRoutes(api, s.db)
	user.RegisterRoutes(api, s.db, s.sessionStore, s.storage)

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
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe: %v", err)
		}
	}()

	return s.gracefulShutdown(httpServer)
}

func (s *Server) gracefulShutdown(server *http.Server) error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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

	redisClient, err := store.ConnectRedis(&store.RedisConfig{
		Host:     cfg.Redis.Host,
		Port:     cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err != nil {
		log.Fatalf("redis: %v", err)
	}

	sessionStore := session.NewStore(redisClient, session.Config{
		CookieName: cfg.Session.CookieName,
		MaxAge:     cfg.Session.MaxAge,
		Secure:     cfg.Session.Secure,
		HTTPOnly:   cfg.Session.HTTPOnly,
		SameSite:   cfg.Session.SameSite,
		Domain:     cfg.Session.Domain,
	})

	stor, err := storage.New(storage.Config{
		Provider: cfg.Storage.Provider,
		Local: storage.LocalConfig{
			BasePath: cfg.Storage.Local.BasePath,
			BaseURL:  cfg.Storage.Local.BaseURL,
		},
		S3: storage.S3Config{
			Bucket:    cfg.Storage.S3.Bucket,
			Region:    cfg.Storage.S3.Region,
			AccessKey: cfg.Storage.S3.AccessKey,
			SecretKey: cfg.Storage.S3.SecretKey,
			BaseURL:   cfg.Storage.S3.BaseURL,
		},
	})
	if err != nil {
		log.Fatalf("storage: %v", err)
	}

	server := NewServer(cfg, db, sessionStore, stor)
	if err := server.Start(); err != nil {
		log.Fatalf("server: %v", err)
	}
}
