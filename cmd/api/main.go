package main

import (
	"fmt"
	"log"
	"todo_api/internal/config"
	"todo_api/internal/database"
	"todo_api/internal/handlers"
	"todo_api/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	var cfg *config.Config
	var err error

	cfg, err = config.Load()

	if err != nil {
		log.Fatal("Failed to load configration:", err)
	}

	var pool *pgxpool.Pool

	pool, err = database.Connect(cfg.DatabaseUrl)

	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}

	defer pool.Close()

	fmt.Println("Todo API Server")
	var router *gin.Engine = gin.Default()

	router.SetTrustedProxies(nil)

	router.GET("/", func(c *gin.Context) {
		// map[string]interface{}
		// map[string]any{}
		c.JSON(200, gin.H{
			"status":   "success",
			"message":  "Todo API is running!",
			"database": "Connected",
		})
	})

	router.POST("/auth/register", handlers.CreateUserHandler(pool))
	router.POST("/auth/login", handlers.LoginHanlder(pool, cfg))

	protected := router.Group("/todos")
	{
		protected.Use(middleware.AuthMiddleware(cfg))

		protected.POST("", handlers.CreateTodo(pool))
		protected.GET("", handlers.GetAllTodos(pool))
		protected.GET("/:id", handlers.GetTodoById(pool))
		protected.PATCH("/:id", handlers.UpdateTodoById(pool))
		protected.DELETE("/:id", handlers.DeleteTodoById(pool))

	}
	// Middleware test route
	router.GET("/protected-test", middleware.AuthMiddleware(cfg), handlers.TestProtectHandler())

	router.Run(":" + cfg.Port)
}
