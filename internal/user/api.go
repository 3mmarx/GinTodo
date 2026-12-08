package user

import (
	"errors"
	"net/http"
	"strings"

	"github.com/3mmarx/GinTodo/internal/auth"
	"github.com/3mmarx/GinTodo/internal/config"
	"github.com/3mmarx/GinTodo/internal/httpx"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// API exposes the user endpoints over HTTP.
type API struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

// NewAPI returns a user API backed by pool and cfg.
func NewAPI(pool *pgxpool.Pool, cfg *config.Config) *API {
	return &API{pool: pool, cfg: cfg}
}

type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=72"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type loginResponse struct {
	Token string `json:"token"`
}

// normalizeEmail makes emails case-insensitive so that one address
// can't be registered twice under different casing.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Register handles POST /auth/register.
func (a *API) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.InternalError(c, err)
		return
	}

	user := &User{
		Email:    normalizeEmail(req.Email),
		Password: string(hashedPassword),
	}

	createdUser, err := CreateUser(c.Request.Context(), a.pool, user)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			httpx.Error(c, http.StatusConflict, "Email is already registered")
			return
		}

		httpx.InternalError(c, err)
		return
	}

	c.JSON(http.StatusCreated, createdUser)
}

// Login handles POST /auth/login.
func (a *API) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, err := GetUserByEmail(c.Request.Context(), a.pool, normalizeEmail(req.Email))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			httpx.Error(c, http.StatusUnauthorized, "Invalid email or password")
			return
		}

		httpx.InternalError(c, err)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		httpx.Error(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	tokenString, err := auth.NewToken(a.cfg, user.ID, user.Email)
	if err != nil {
		httpx.InternalError(c, err)
		return
	}

	c.JSON(http.StatusOK, loginResponse{Token: tokenString})
}
