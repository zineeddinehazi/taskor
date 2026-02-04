package utils

import (
	"example/taskor/internal/config"
	"example/taskor/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(user *models.User, cfg *config.Config) (string, error) {
	// paylaod
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Use of []bytes because of HS256 method.
	JWTSecretBytes := []byte(cfg.JWTSecret)
	tokenString, err := token.SignedString(JWTSecretBytes)
	return tokenString, err
}
