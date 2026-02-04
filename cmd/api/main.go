package main

import (
	"example/taskor/internal/config"
	"example/taskor/internal/database"
	"example/taskor/internal/handlers"
	"example/taskor/internal/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

func rootHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"message":  "Task API is running!",
		"status":   "success",
		"database": "connected",
	})
}

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	pool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	router := gin.Default()

	// Hide air warnings.
	router.SetTrustedProxies(nil)

	router.GET("/", rootHandler)

	router.POST("/auth/register", handlers.CreateUserHandler(pool))
	router.POST("/auth/login", handlers.LoginHandler(pool, cfg))

	protected := router.Group("/tasks")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		protected.POST("", handlers.CreateTaskHandler(pool))
		protected.GET("", handlers.GetAllTasksHandler(pool))
		protected.GET("/:id", handlers.GetTaskByIDHandler(pool))
		protected.DELETE("/:id", handlers.DeleteTaskHandler(pool))
		protected.PATCH("/:id", handlers.UpdateTaskHandler(pool))
	}

	// Middleware test route.
	router.GET("/protected", middleware.AuthMiddleware(cfg), handlers.TestProtectedHandler(pool))

	router.Run(":" + cfg.Port)
}
