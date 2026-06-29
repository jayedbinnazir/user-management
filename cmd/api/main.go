package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/config"
	"github.com/jayedbinnazir/user-management/pkg/database"
	_ "github.com/lib/pq"
)

func main() {
	fmt.Println("Server starting.....")

	//Load configurations
	cfg, confErr := config.ConfigLoader()

	if confErr != nil {
		log.Fatalf("Error Loading Configuration")
	}

	fmt.Println(cfg)

	dbConfig := database.DatabaseConfig{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		Name:     cfg.Database.Name,
		DbSsl:    cfg.Database.DbSsl,
	}

	if _, err := database.ConnectDb(&dbConfig); err != nil {
		log.Fatalf("Database connection Failed")
	}

	//create Gin router engine
	//logger and Recover middleware are default settled
	router := gin.Default()

	// router.Use(LoggingMiddleware(), NextMiddleware())
	// router.Use(RequestHeaders())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
			"status":  http.StatusOK,
		})
	})

	err := router.Run(fmt.Sprintf(":%s", cfg.Server.Port))

	if err != nil {
		panic(err)
	}

}
