package main

import (
	"context"
	"log"
	"time"

	"github.com/3mmarx/GinTodo/internal/config"
	"github.com/3mmarx/GinTodo/internal/database"
	"github.com/3mmarx/GinTodo/internal/handlers"
	"github.com/3mmarx/GinTodo/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "success",
		})
	})

	auth := r.Group("/auth")
	{
		auth.POST("/register", handlers.CreateUserHandler(pool))
		auth.POST("/login", handlers.LoginHandler(pool, cfg))
	}

	todos := r.Group("/todos")
	todos.Use(middlewares.AuthMiddleware(cfg))
	{
		todos.POST("", handlers.CreateTodoHandler(pool))
		todos.GET("", handlers.GetAllTodosHandler(pool))
		todos.GET("/:id", handlers.GetTodoByIDHandler(pool))
		todos.PUT("/:id", handlers.UpdateTodoHandler(pool))
		todos.DELETE("/:id", handlers.DeleteTodoHandler(pool))
	}

	r.Run(":" + cfg.Port)
}
