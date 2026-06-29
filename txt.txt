package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jayedbinnazir/user-management/internal/config"
	"github.com/jayedbinnazir/user-management/pkg/database"
	_ "github.com/lib/pq"
)

type User struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

var users = make(map[int]User)

//middlewares

func LoggingMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		fmt.Println("Logging Middleware")
		fmt.Println("calling next")
		ctx.Next()
	}

}
func NextMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		fmt.Println("Next middleware")

		ctx.Next()
		fmt.Println("never execute")
	}
}

func RequestHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		fmt.Println(c.Request.Header)
		fmt.Println(c.Request.URL)
		fmt.Println(c.Request.URL.Path)
		fmt.Println(c.Request.URL.Query())
		fmt.Println(c.Request.URL.Host)

		c.Next()
	}

}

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

	router.GET("/user/:id", func(ctx *gin.Context) {
		id := ctx.Param("id")
		//8080/user/123
		ctx.JSON(http.StatusOK, gin.H{
			"userId":  id,
			"message": "User found",
		})

	})
	router.GET("/users", func(ctx *gin.Context) {

		ctx.JSON(http.StatusOK, gin.H{
			"userId":  users,
			"message": "User found",
		})

	})

	///user/search?l=Golang&Page=1
	router.GET("/search", func(ctx *gin.Context) {
		language := ctx.Query("l")
		page := ctx.DefaultQuery("Page", "1")

		//8080/user/123
		ctx.JSON(http.StatusOK, gin.H{
			"Language": language,
			"page":     page,
		})

	})

	router.POST("/user", func(c *gin.Context) {
		//first tell Gin the data type to receive
		var user User

		//Bind Json to struct means check the data received data is matched with struct or not
		if err := c.BindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Invalid Request",
				"status":  http.StatusBadRequest,
			})

			return
		}
		//save in database
		last := len(users)
		users[last] = user

		c.JSON(http.StatusCreated, gin.H{
			"message": "user created successfully",
			"status":  http.StatusCreated,
			"data":    user,
		})
	})

	router.POST("/user/bulk", func(c *gin.Context) {
		//first tell Gin the data type to receive
		inputs := []User{}

		//Bind Json to struct means check the data received data is matched with struct or not
		if err := c.ShouldBindJSON(&inputs); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Invalid Request",
				"status":  http.StatusBadRequest,
			})

			return
		}
		fmt.Println(users)

		//save in database
		var newUsers = make([]User, 0, len(inputs))

		for i, e := range inputs {
			last := len(users)
			users[last+i] = e
			newUsers = append(newUsers, e)
		}

		fmt.Println(users)

		fmt.Println(newUsers)

		c.JSON(http.StatusCreated, gin.H{
			"message": "user created successfully",
			"status":  http.StatusCreated,
			"data":    newUsers,
		})
	})

	//Partial Update---> change id:4 name to jayed bin nazir
	router.PATCH("/user/update/:id", func(c *gin.Context) {

		var input User

		idstr := c.Param("id")
		//check id exists or not
		id, err := strconv.Atoi(idstr)
		if err != nil {
			fmt.Println(err)
			return
		}

		existing, ok := users[id]

		if !ok {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Not Found",
				"status":  http.StatusNotFound,
			})

			return
		}

		if err := c.BindJSON(&input); err != nil {
			c.JSON(400, gin.H{"message": "invalid"})
			return
		}

		t := reflect.TypeOf(input)
		v := reflect.ValueOf(input)
		existingValue := reflect.ValueOf(&existing).Elem()

		for i := 0; i < t.NumField(); i++ {

			if v.Field(i).IsZero() {
				continue
			}
			existingValue.Field(i).Set(v.Field(i))

		}

		users[id] = existing

	})

	//router group
	api := router.Group("/api/v1")
	{

		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "pong",
				"status":  http.StatusOK,
			})
		})
		user := api.Group("/user")
		{
			user.GET(":id", func(ctx *gin.Context) {
				id := ctx.Param("id")
				//8080/user/123
				ctx.JSON(http.StatusOK, gin.H{
					"userId":  id,
					"message": "User found",
				})

			})
		}

	}

	api.POST("/uploads", func(c *gin.Context) {
		file, err := c.FormFile("file")

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "file required",
			})
			return
		}

		if err := c.SaveUploadedFile(file, "./uploads/"+file.Filename); err != nil {

			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "upload failed",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Uploaded successful",
			"status":  http.StatusOK,
		})

	})

	api.POST("/uploads/multiple", func(c *gin.Context) {

		const (
			MB      = 1 << 20
			MaxSize = 10 * MB
		)

		c.Request.Body = http.MaxBytesReader(
			c.Writer,
			c.Request.Body,
			MaxSize, //10*2^20
		)
		form, err := c.MultipartForm()

		if err != nil {
			c.JSON(400, gin.H{"message": "invalid request or file size exceeded"})
			return
		}

		files := form.File["files"]

		if len(files) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "File not provided",
			})
			return
		}

		var uploadedFiles []string

		//before saving the file choose an unique name

		for _, file := range files {

			if file.Size > MB*5 {
				c.JSON(http.StatusConflict, gin.H{
					"message": "file size exceeded 2MB",
				})
			}
			wd, e := os.Getwd()
			if e != nil {
				fmt.Println(e)
			}

			uploadPath := filepath.Join(wd, "uploads")

			uniqueName := fmt.Sprintf("%d%s", time.Now().UnixNano(), file.Filename)
			if err := c.SaveUploadedFile(file, filepath.Join(uploadPath, uniqueName)); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"message": "File saving Failed",
				})
				return
			}

			uploadedFiles = append(uploadedFiles, uniqueName)
		}

		c.JSON(200, gin.H{
			"message":     "files uploaded",
			"ContentSize": len(uploadedFiles),
			"uploadFiles": uploadedFiles,
		})

	})

	err := router.Run(fmt.Sprintf(":%s", cfg.Server.Port))

	if err != nil {
		panic(err)
	}

}

// user-management/
// │
// ├── cmd/
// │   └── api/
// │       └── main.go                    # Application entry point
// │
// ├── internal/                          # PRIVATE - Only for this project
// │   │
// │   ├── user/                          # User Module (DDD Bounded Context)
// │   │   ├── domain/
// │   │   │   ├── user.go               # User entity with business rules
// │   │   │   └── user_status.go        # UserStatus enum
// │   │   ├── dto/
// │   │   │   └── user_dto.go           # Request/Response DTOs
// │   │   ├── repository/
// │   │   │   └── user_repository.go    # Repository INTERFACE (what operations)
// │   │   ├── service/
// │   │   │   └── user_service.go       # Business logic IMPLEMENTATION
// │   │   ├── handler/
// │   │   │   └── user_handler.go       # HTTP handlers
// │   │   └── routes.go                  # User route registration
// │   │
// │   ├── role/                          # Role Module (same structure)
// │   │   ├── domain/
// │   │   │   ├── role.go
// │   │   │   └── role_permission.go    # RolePermission enum
// │   │   ├── dto/
// │   │   │   └── role_dto.go
// │   │   ├── repository/
// │   │   │   └── role_repository.go
// │   │   ├── service/
// │   │   │   └── role_service.go
// │   │   ├── handler/
// │   │   │   └── role_handler.go
// │   │   └── routes.go
// │   │
// │   ├── auth/                          # Authentication Module
// │   │   ├── jwt.go                    # JWT generation/validation
// │   │   ├── middleware.go             # Auth middleware
// │   │   └── auth_service.go           # Auth business logic
// │   │
// │   ├── middleware/                    # HTTP Middleware
// │   │   ├── error_handler.go          # Centralized error handling
// │   │   ├── logger.go                 # Request logging
// │   │   ├── cors.go                   # CORS configuration
// │   │   ├── rate_limiter.go           # Rate limiting
// │   │   └── request_id.go             # Request ID generation
// │   │
// │   ├── container/                     # Dependency Injection
// │   │   └── container.go              # DI container (wires everything)
// │   │
// │   └── config/                        # Configuration
// │       └── config.go                 # Config loader & validator
// │
// ├── pkg/                               # PUBLIC - Can be used by other projects
// │   │
// │   ├── database/                      # Database utilities
// │   │   ├── postgres.go               # PostgreSQL connection
// │   │   └── migrations.go             # Migration runner
// │   │
// │   ├── response/                      # Standardized responses
// │   │   └── response.go               # JSON response formatter
// │   │
// │   ├── errors/                        # Error handling
// │   │   └── errors.go                 # Custom error types & codes
// │   │
// │   └── validator/                     # Validation
// │       └── validator.go              # Request validation
// │
// ├── migrations/                        # Database Migrations
// │   ├── 000001_create_roles_table.up.sql
// │   ├── 000001_create_roles_table.down.sql
// │   ├── 000002_create_users_table.up.sql
// │   ├── 000002_create_users_table.down.sql
// │   └── 000003_seed_roles.up.sql
// │
// ├── configs/                           # Configuration Files
// │   ├── config.yaml                    # Base config
// │   ├── config.dev.yaml               # Development overrides
// │   ├── config.test.yaml              # Test overrides
// │   └── config.prod.yaml              # Production overrides
// │
// ├── docker/                            # Docker Configuration
// │   └── Dockerfile                    # Container definition
// │
// ├── scripts/                           # Utility Scripts
// │   ├── build.sh                      # Build script
// │   ├── test.sh                       # Test script
// │   └── migrate.sh                    # Migration script
// │
// ├── tests/                             # Testing
// │   ├── unit/                         # Unit tests
// │   │   ├── user_service_test.go
// │   │   └── user_handler_test.go
// │   └── integration/                  # Integration tests
// │       ├── user_repository_test.go
// │       └── api_test.go
// │
// ├── .env.dev                           # Development environment variables
// ├── .env.test                          # Test environment variables
// ├── .env.prod                          # Production environment variables
// ├── .gitignore                         # Git ignore rules
// ├── docker-compose.yml                 # Docker orchestration
// ├── go.mod                             # Go module definition
// ├── go.sum                             # Dependency checksums
// ├── Makefile                           # Task automation
// └── README.md                          # Project documentation
