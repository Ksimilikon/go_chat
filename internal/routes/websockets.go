package routes

import (
	"go_demo/internal/controllers"
	"log/slog"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TODO:add auth on token
func RegWebsockets(router *gin.Engine, db *gorm.DB, logger *slog.Logger) {
	ws := router.Group("/ws")
	{
		ws.GET("/chats", func(c *gin.Context) {
			controllers.WebsocketMessages(c)
		})
	}
}
