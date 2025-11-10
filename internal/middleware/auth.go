// Package middleware provides HTTP middleware functions for request processing.
package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/c2h5oh/hide"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mihil99/uwt-api/internal/config"
	"github.com/mihil99/uwt-api/internal/domain"
)

// AuthMiddleware validates JWT tokens and extracts user ID from request headers.
// Expects Authorization header with Bearer token format.
// Validates token signature and expiry, then stores userId in Gin context.
// Returns 401 Unauthorized if token is missing, invalid, or expired.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Bearer token missing"})
			return
		}
		claims := &domain.AuthClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(config.Get().Security.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}
		obfuscatedUserId, err := strconv.ParseUint(claims.UserId, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			return
		}
		userId := hide.Default.Uint64Deobfuscate(obfuscatedUserId)
		c.Set("userId", userId)
		c.Next()
	}
}
