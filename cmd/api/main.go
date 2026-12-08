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

	users := user.NewAPI(pool, cfg)
	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/register", users.Register)
		authRoutes.POST("/login", users.Login)
	}

	todos := todo.NewAPI(pool)
	todosRoutes := r.Group("/todos")
	todosRoutes.Use(auth.AuthMiddleware(cfg))
	{
		todosRoutes.POST("", todos.Create)
		todosRoutes.GET("", todos.List)
		todosRoutes.GET("/:id", todos.Get)
		todosRoutes.PUT("/:id", todos.Update)
		todosRoutes.DELETE("/:id", todos.Delete)
	}

	r.Run(":" + cfg.Port)
}
