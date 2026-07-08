package middleware

import (
	"encoding/json"
	"example/taskor/internal/config"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newTestRouter(cfg *config.Config) *gin.Engine {
	router := gin.New()
	router.GET("/protected", AuthMiddleware(cfg), func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})
	return router
}

func signToken(t *testing.T, secret string, method jwt.SigningMethod, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(method, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign test token: %v", err)
	}
	return signed
}

func validClaims(userID string) jwt.MapClaims {
	return jwt.MapClaims{
		"user_id": userID,
		"email":   "user@example.com",
		"exp":     time.Now().Add(time.Hour).Unix(),
	}
}

func TestAuthMiddleware(t *testing.T) {
	const secret = "test-secret"
	cfg := &config.Config{JWTSecret: secret}

	tests := []struct {
		name           string
		authHeader     string
		wantStatus     int
		wantBodySubstr string
	}{
		{
			name:           "missing header",
			authHeader:     "",
			wantStatus:     http.StatusUnauthorized,
			wantBodySubstr: "Authorization header required",
		},
		{
			name:           "missing bearer prefix",
			authHeader:     signToken(t, secret, jwt.SigningMethodHS256, validClaims("user-1")),
			wantStatus:     http.StatusUnauthorized,
			wantBodySubstr: "Invalid authorization header format",
		},
		{
			name:           "empty bearer token",
			authHeader:     "Bearer ",
			wantStatus:     http.StatusUnauthorized,
			wantBodySubstr: "Invalid authorization header format",
		},
		{
			name:           "malformed token",
			authHeader:     "Bearer not-a-jwt",
			wantStatus:     http.StatusUnauthorized,
			wantBodySubstr: "Invalid or expired token",
		},
		{
			name:           "wrong signing secret",
			authHeader:     "Bearer " + signToken(t, "other-secret", jwt.SigningMethodHS256, validClaims("user-1")),
			wantStatus:     http.StatusUnauthorized,
			wantBodySubstr: "Invalid or expired token",
		},
		{
			name:           "unexpected signing method",
			authHeader:     "Bearer " + signToken(t, secret, jwt.SigningMethodHS384, validClaims("user-1")),
			wantStatus:     http.StatusUnauthorized,
			wantBodySubstr: "Invalid or expired token",
		},
		{
			name: "expired token",
			authHeader: "Bearer " + signToken(t, secret, jwt.SigningMethodHS256, jwt.MapClaims{
				"user_id": "user-1",
				"email":   "user@example.com",
				"exp":     time.Now().Add(-time.Hour).Unix(),
			}),
			wantStatus:     http.StatusUnauthorized,
			wantBodySubstr: "Invalid or expired token",
		},
		{
			name: "missing user_id claim",
			authHeader: "Bearer " + signToken(t, secret, jwt.SigningMethodHS256, jwt.MapClaims{
				"email": "user@example.com",
				"exp":   time.Now().Add(time.Hour).Unix(),
			}),
			wantStatus:     http.StatusUnauthorized,
			wantBodySubstr: "Invalid token claims",
		},
		{
			name:           "valid token",
			authHeader:     "Bearer " + signToken(t, secret, jwt.SigningMethodHS256, validClaims("user-1")),
			wantStatus:     http.StatusOK,
			wantBodySubstr: "user-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newTestRouter(cfg)
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d (body: %s)", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.wantBodySubstr) {
				t.Errorf("expected body to contain %q, got %q", tt.wantBodySubstr, rec.Body.String())
			}
		})
	}
}

func TestAuthMiddleware_SetsUserIDInContext(t *testing.T) {
	const secret = "test-secret"
	cfg := &config.Config{JWTSecret: secret}
	router := newTestRouter(cfg)

	token := signToken(t, secret, jwt.SigningMethodHS256, validClaims("user-42"))
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	var body struct {
		UserID string `json:"user_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err)
	}
	if body.UserID != "user-42" {
		t.Errorf("expected user_id %q in context, got %q", "user-42", body.UserID)
	}
}
