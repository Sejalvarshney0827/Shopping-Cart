package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"shopping-cart/initializers"
	"shopping-cart/models"
)

// RequireAuth is a middleware that ensures the user is authenticated
func RequireAuth(c *gin.Context) {
    authHeader := c.GetHeader("Authorization")
    if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized - No token"})
        c.Abort()
        return
    }

    tokenString := strings.TrimPrefix(authHeader, "Bearer ")

    token, err := jwt.ParseWithClaims(tokenString, &jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(os.Getenv("JWT_SECRET")), nil
    })

    if err != nil || !token.Valid {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized - Invalid token"})
        c.Abort()
        return
    }

    if claims, ok := token.Claims.(*jwt.MapClaims); ok && token.Valid {
        userID := uint((*claims)["user_id"].(float64))
        var user models.User
        if err := initializers.DB.First(&user, userID).Error; err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
            c.Abort()
            return
        }

        // Check token matches stored token for single session
        if user.Token != tokenString {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Token expired or invalidated"})
            c.Abort()
            return
        }

        c.Set("user", user)
        c.Next()
    } else {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
        c.Abort()
        return
    }
}