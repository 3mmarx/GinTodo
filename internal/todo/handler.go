package todo

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/3mmarx/GinTodo/internal/auth"
	"github.com/3mmarx/GinTodo/internal/httpx"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type createTodoInput struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}

type updateTodoInput struct {
	Title     *string `json:"title" binding:"omitempty,min=1"`
	Completed *bool   `json:"completed"`
}

// todoID parses the :id path parameter and writes a 400 response on failure.
func todoID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		httpx.Error(c, http.StatusBadRequest, "Invalid todo ID")
		return 0, false
	}

	return id, true
}

func CreateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := auth.UserID(c)
		if !ok {
			return
		}

		var input createTodoInput
		if err := c.ShouldBindJSON(&input); err != nil {
			httpx.Error(c, http.StatusBadRequest, "Invalid request body")
			return
		}

		todo, err := CreateTodo(c.Request.Context(), pool, input.Title, input.Completed, userID)
		if err != nil {
			httpx.InternalError(c, err)
			return
		}

		c.JSON(http.StatusCreated, todo)
	}
}

func GetAllTodosHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := auth.UserID(c)
		if !ok {
			return
		}

		todos, err := GetAllTodos(c.Request.Context(), pool, userID)
		if err != nil {
			httpx.InternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, todos)
	}
}

func GetTodoByIDHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := auth.UserID(c)
		if !ok {
			return
		}

		id, ok := todoID(c)
		if !ok {
			return
		}

		todo, err := GetTodoByID(c.Request.Context(), pool, id, userID)
		if err != nil {
			if errors.Is(err, ErrTodoNotFound) {
				httpx.Error(c, http.StatusNotFound, "Todo not found")
				return
			}

			httpx.InternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, todo)
	}
}

func UpdateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := auth.UserID(c)
		if !ok {
			return
		}

		id, ok := todoID(c)
		if !ok {
			return
		}

		var input updateTodoInput
		if err := c.ShouldBindJSON(&input); err != nil {
			httpx.Error(c, http.StatusBadRequest, "Invalid request body")
			return
		}

		if input.Title == nil && input.Completed == nil {
			httpx.Error(c, http.StatusBadRequest, "At least one field must be provided")
			return
		}

		todo, err := UpdateTodo(c.Request.Context(), pool, id, input.Title, input.Completed, userID)
		if err != nil {
			if errors.Is(err, ErrTodoNotFound) {
				httpx.Error(c, http.StatusNotFound, "Todo not found")
				return
			}

			httpx.InternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, todo)
	}
}

func DeleteTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := auth.UserID(c)
		if !ok {
			return
		}

		id, ok := todoID(c)
		if !ok {
			return
		}

		if err := DeleteTodo(c.Request.Context(), pool, id, userID); err != nil {
			if errors.Is(err, ErrTodoNotFound) {
				httpx.Error(c, http.StatusNotFound, "Todo not found")
				return
			}

			httpx.InternalError(c, err)
			return
		}

		c.Status(http.StatusNoContent)
	}
}
