package main

import (
	"fmt"
	"log"
	"myid-go-backend/internal/auth/model"
	myidService "myid-go-backend/internal/my_id/service"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"myid-go-backend/internal/auth/middleware"
	"myid-go-backend/internal/auth/repo"
	authService "myid-go-backend/internal/auth/service"
	myIDHandler "myid-go-backend/internal/my_id/handler/http"
	myIDService "myid-go-backend/internal/my_id/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load env
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, using system environment")
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		panic("DB_URL is not set")
	}

	// --- Connect DB (GORM v2)
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}
	defer sqlDB.Close()

	// --- Services ---
	integrationService := myidService.IntegrationService{DB: db}

	authRepo := repo.NewAuthRepo(db)
	authSvc := authService.NewAuthService(authRepo)

	// Init MyID service + handler
	myIDSvc := myIDService.NewMyIDService(db)
	myIDHnd := myIDHandler.NewMyIDHandler(myIDSvc)

	// --- Gin router ---
	r := gin.Default()

	// Public
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Protected routes
	protected := r.Group("/api", middleware.BasicAuthMiddleware(authSvc))
	{
		protected.GET("/profile", func(c *gin.Context) {
			user, _ := c.Get("user")
			c.JSON(200, gin.H{"message": "Welcome to profile", "user": user})
		})

		protected.GET("/settings", func(c *gin.Context) {
			user, _ := c.Get("user")
			c.JSON(200, gin.H{"message": "Settings page", "user": user})
		})
		// POST /access_token route
		protected.POST("/access_token", myIDHnd.AccessToken)

		protected.GET("/check-organization-myid", func(c *gin.Context) {
			u, _ := c.Get("user")
			user, ok := u.(*model.User)
			if !ok {
				c.JSON(500, gin.H{"error": "invalid user type"})
				return
			}

			enabled, err := integrationService.CheckOrganizationMyID(c, uint32(uint(*user.OrganizationID)))
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}

			c.JSON(200, gin.H{
				"message": "Check MyId organization",
				"enabled": enabled,
				"user":    user.ToSafeUser(),
			})
		})
	}

	r.Run(":8080")
}
