package handlers

import (
	"errors"
	"example/taskor/internal/config"
	"example/taskor/internal/models"
	"example/taskor/internal/repository"
	"example/taskor/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func CreateUserHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var registerRequest models.RegisterRequest
		if err := c.ShouldBindJSON(&registerRequest); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if len(registerRequest.Password) < 8 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Password should be at list 8 characters long"})
			return
		}
		hashedPassword, err := utils.Hash(registerRequest.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password" + err.Error()})
			return
		}
		createdUser, err := repository.CreateUser(pool, registerRequest.Email, hashedPassword)

		if err != nil {
			// Declares a variable to hold a PostgreSQL-specific error type.
			var pgErr *pgconn.PgError
			// Uses Go's errors.As() function to check if the generic err
			// can be converted to a *pgconn.PgError type.
			// Returns true if err is (or wraps) a PostgreSQL error,
			// and assigns it to pgErr.
			// Checks if the PostgreSQL error code is exactly 23505,
			// which means "unique_violation" - a duplicate key violates a unique constraint.
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				// This IS a duplicate email error
				c.JSON(http.StatusConflict, gin.H{"error": "Email already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, createdUser)
	}
}

func LoginHandler(pool *pgxpool.Pool, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var loginRequest models.RegisterRequest
		if err := c.ShouldBindJSON(&loginRequest); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		user, err := repository.GetUserByEmail(pool, loginRequest.Email)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
		hashedPasswordBytes := []byte(user.Password)
		loginPasswordBytes := []byte(loginRequest.Password)
		if err = bcrypt.CompareHashAndPassword(hashedPasswordBytes, loginPasswordBytes); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
		token, err := utils.GenerateToken(user, cfg)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token. " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.LoginResponse{Token: token})
	}
}

func TestProtectedHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not found in context"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"mesasge": "Protected route accessed successfully", "user_id": userID})
	}
}
