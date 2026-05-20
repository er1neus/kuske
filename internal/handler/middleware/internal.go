package middleware

import (
	"crypto/subtle"

	"github.com/gin-gonic/gin"
)

func RequireInternalToken(expected string) gin.HandlerFunc {
	return func(c *gin.Context) {
		got := c.GetHeader("X-Internal-Token")
		if expected == "" || subtle.ConstantTimeCompare([]byte(got), []byte(expected)) != 1 {
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized internal request"})
			return
		}
		c.Next()
	}
}
