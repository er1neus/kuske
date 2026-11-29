package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestRequireAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret-with-enough-entropy"

	tests := []struct {
		name       string
		method     jwt.SigningMethod
		claims     authClaims
		wantStatus int
	}{
		{
			name:   "accepts valid HS256 token",
			method: jwt.SigningMethodHS256,
			claims: authClaims{
				UserID: 42,
				RegisteredClaims: jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				},
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:   "rejects another HMAC algorithm",
			method: jwt.SigningMethodHS384,
			claims: authClaims{
				UserID: 42,
				RegisteredClaims: jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "rejects expired token",
			method: jwt.SigningMethodHS256,
			claims: authClaims{
				UserID: 42,
				RegisteredClaims: jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "rejects missing user id",
			method:     jwt.SigningMethodHS256,
			claims:     authClaims{RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}},
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := jwt.NewWithClaims(tt.method, tt.claims)
			tokenString, err := token.SignedString([]byte(secret))
			if err != nil {
				t.Fatalf("sign token: %v", err)
			}

			router := gin.New()
			router.Use(RequireAuth(secret))
			router.GET("/protected", func(c *gin.Context) {
				userID, ok := c.Get("userID")
				if !ok || userID != int64(42) {
					c.AbortWithStatus(http.StatusInternalServerError)
					return
				}
				c.Status(http.StatusNoContent)
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req.AddCookie(&http.Cookie{Name: "token", Value: tokenString})
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)

			if res.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", res.Code, tt.wantStatus)
			}
		})
	}
}
