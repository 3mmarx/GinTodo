package main

import (
	"context"
	"log"
	"time"

	"github.com/3mmarx/GinTodo/internal/auth"
	"github.com/3mmarx/GinTodo/internal/config"
	"github.com/3mmarx/GinTodo/internal/database"
	"github.com/3mmarx/GinTodo/internal/todo"
	"github.com/3mmarx/GinTodo/internal/user"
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

	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/register", user.CreateUserHandler(pool))
		authRoutes.POST("/login", user.LoginHandler(pool, cfg))
	}

	todos := r.Group("/todos")
	todos.Use(auth.AuthMiddleware(cfg))
	{
		todos.POST("", todo.CreateTodoHandler(pool))
		todos.GET("", todo.GetAllTodosHandler(pool))
		todos.GET("/:id", todo.GetTodoByIDHandler(pool))
		todos.PUT("/:id", todo.UpdateTodoHandler(pool))
		todos.DELETE("/:id", todo.DeleteTodoHandler(pool))
	}

	r.Run(":" + cfg.Port)
}
