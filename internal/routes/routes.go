package routes

import (
	"go_demo/internal/controllers"
	"go_demo/internal/dto"
	"go_demo/internal/middlewares"
	"go_demo/internal/models"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegAuthRoutes(router *gin.Engine, db *gorm.DB, logger *slog.Logger) {
	no := "routes.RegAuthRoutes"
	auth := router.Group("/auth")
	{
		auth.POST("/auth", func(c *gin.Context) {
			err := controllers.Authoriz(c, db)
			if err != nil {
				logger.Error("%s: %w", no, err)
			}
		})
		auth.POST("/reg", func(c *gin.Context) {
			err := controllers.Register(c, db)
			if err != nil {
				logger.Error("%s: %w", no, err)
			}
		})
		// auth.POST("/get-token")
	}
}

// TODO: refactore && move to controllers
func RegIsAuthRoutes(router *gin.Engine, db *gorm.DB, logger *slog.Logger) {
	no := "routes.RegIsAuthRoutes"
	authorized := router.Group("/user")
	authorized.Use(middlewares.AuthMiddleware())
	{
		authorized.GET("/check-auth", func(c *gin.Context) {
			c.JSON(200, gin.H{"isAuth": true})
		})
		authorized.GET("/search-users", func(c *gin.Context) {
			input := c.DefaultQuery("input", "")
			offset := c.DefaultQuery("offset", "0")
			_ = offset
			var users []models.User
			if input == "" {
				result := db.Limit(10).Offset(0).Find(&users)
				if result.Error != nil {
					logger.Error("%s: %w", no, result.Error)
					return
				}
			} else {
				result := db.Where("name  = ?", input).Limit(10).Offset(0).Find(&users)
				if result.Error != nil {
					logger.Error("%s: %w", no, result.Error)
					return
				}
			}

			usersDTO := make([]dto.UserDTO, 0, len(users))
			for _, u := range users {
				usersDTO = append(usersDTO, dto.UserDTO{u.ID, u.Name, u.Email})
			}
			c.JSON(200, gin.H{"users": usersDTO})
		})
		authorized.GET("/chats", func(c *gin.Context) {
			userID, _ := c.Get("UserID")
			var chats []dto.ChatDTO
			result := db.Raw(`select chats.id, chats.name, chats.created_at from chats
				join user_has_chat on chats.id=user_has_chat.chat_id
				where user_has_chat.user_id=? and chats.deleted_at IS NULL;`, userID).Find(&chats)
			if result.Error != nil {
				logger.Error("%s: %w", result.Error)
				c.Status(500)
				return
			}
			logger.Debug("dto chats %+v/n", chats)
			c.JSON(200, gin.H{"chats": chats})
		})

		authorized.GET("/get", func(c *gin.Context) {
			var user models.User
			userID, isExist := c.Get("UserID")
			if !isExist {
				c.Status(404)
				return
			}
			result := db.Where("id = ?", userID).First(&user)
			if result.Error != nil {
				c.Status(500)
				logger.Error("%s: %w", no, result.Error)
				return
			}
			c.JSON(200, gin.H{"user": gin.H{
				"id":    user.ID,
				"email": user.Email,
				"name":  user.Name,
			}})
		})

		authorized.POST("/chat/messages", func(c *gin.Context) {
			var messages []models.Message
			var requestData dto.ChatRequest
			if err := c.ShouldBindJSON(&requestData); err != nil {
				logger.Error(err.Error())
				c.Status(500)
				return
			}
			userID, _ := c.Get("UserID")
			result := db.Raw(`select messages.* from chats
				join messages on chats.id=messages.chat_id
				where chats.id = ? and messages.deleted_at IS NULL and chats.user_id = ?
				order by messages.updated_at asc;`, requestData.ID, userID).Find(&messages)
			if result.Error != nil {
				logger.Error(result.Error.Error())
				c.Status(500)
				return
			}

			c.JSON(200, gin.H{
				"messages": messages,
			})
		})
		authorized.POST("/logout", func(c *gin.Context) {
			tokenString := c.GetHeader("Authorization")
			result := db.Where("token = ?", tokenString).Delete(&models.Token{})
			if result.Error != nil {
				c.Status(500)
				logger.Error(result.Error.Error())
				return
			}
			c.Status(200)
		})
		authorized.POST("/send-message", func(c *gin.Context) {
			var messageRequest dto.MessageRequest
			if err := c.ShouldBindJSON(&messageRequest); err != nil {
				logger.Error(err.Error())
				c.Status(http.StatusBadRequest)
				return
			}
			userID, _ := c.Get("UserID")
			id, ok := userID.(uint)
			if !ok {
				c.Status(500)
				return
			}
			result := db.Create(&models.Message{
				Message: messageRequest.Message,
				UserID:  id,
				ChatID:  messageRequest.ChatID,
			})
			if result.Error != nil {
				logger.Error(result.Error.Error())
				c.Status(500)
				return
			}
			c.Status(200)
		})
	}
}
