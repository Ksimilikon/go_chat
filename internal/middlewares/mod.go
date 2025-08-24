package middlewares

import (
	"go_demo/internal/global"
	"go_demo/internal/models"
	"time"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.AbortWithStatus(401)
		}
		var token models.Token
		if global.DB.Where("token = ? and expires_at > ?", tokenString, time.Now()).First(&token).Error != nil {
			c.AbortWithStatus(401)
			return
		}
		c.Set("UserID", token.UserID)
		c.Next()
	}
}
