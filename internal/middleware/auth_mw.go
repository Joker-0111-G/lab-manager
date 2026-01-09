package middleware

import (
	"github.com/gin-gonic/gin"
	"lab-manager/internal/utils"
	"net/http"
	"strings"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie("token")
		if err != nil || tokenString == "" {
			// 尝试从 Header 获取 (Bearer token)
			authHeader := c.GetHeader("Authorization")
			if authHeader != "" {
				tokenString = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		if tokenString == "" {
			c.Redirect(http.StatusFound, "/auth/login")
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(tokenString)
		if err != nil {
			c.SetCookie("token", "", -1, "/", "", false, true)
			c.Redirect(http.StatusFound, "/auth/login")
			c.Abort()
			return
		}

		// 存入上下文
		c.Set("userID", claims.UserID)
		c.Set("userRole", claims.Role)
		c.Set("userName", claims.Name)
		c.Next()
	}
}

// RoleMiddleware 检查权限
func RoleMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := c.GetString("userRole")
		allowed := false
		for _, r := range roles {
			if r == userRole {
				allowed = true
				break
			}
		}
		if !allowed {
			c.String(http.StatusForbidden, "Forbidden: Insufficient permissions")
			c.Abort()
			return
		}
		c.Next()
	}
}