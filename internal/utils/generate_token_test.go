package utils

import (
	"example/taskor/internal/config"
	"example/taskor/internal/models"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateToken(t *testing.T) {
	cfg := &config.Config{JWTSecret: "test-secret"}
	user := &models.User{ID: "user-123", Email: "user@example.com"}

	tokenString, err := GenerateToken(user, cfg)
	if err != nil {
		t.Fatalf("GenerateToken returned unexpected error: %v", err)
	}
	if tokenString == "" {
		t.Fatal("GenerateToken returned an empty token")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(cfg.JWTSecret), nil
	})
	if err != nil {
		t.Fatalf("failed to parse generated token: %v", err)
	}
	if !token.Valid {
		t.Fatal("generated token is not valid")
	}
	if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
		t.Errorf("expected signing method %s, got %s", jwt.SigningMethodHS256.Alg(), token.Method.Alg())
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("token claims are not of type jwt.MapClaims")
	}
	if claims["user_id"] != user.ID {
		t.Errorf("expected user_id claim %q, got %v", user.ID, claims["user_id"])
	}
	if claims["email"] != user.Email {
		t.Errorf("expected email claim %q, got %v", user.Email, claims["email"])
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		t.Fatal("exp claim missing or not a number")
	}
	expTime := time.Unix(int64(exp), 0)
	wantExp := time.Now().Add(24 * time.Hour)
	if diff := wantExp.Sub(expTime); diff < -time.Minute || diff > time.Minute {
		t.Errorf("expected exp to be ~24h from now, got %v (diff %v)", expTime, diff)
	}
}

func TestGenerateToken_WrongSecretFailsVerification(t *testing.T) {
	cfg := &config.Config{JWTSecret: "correct-secret"}
	user := &models.User{ID: "user-123", Email: "user@example.com"}

	tokenString, err := GenerateToken(user, cfg)
	if err != nil {
		t.Fatalf("GenerateToken returned unexpected error: %v", err)
	}

	_, err = jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte("wrong-secret"), nil
	})
	if err == nil {
		t.Error("expected verification with wrong secret to fail, got nil error")
	}
}
