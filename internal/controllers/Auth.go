package controllers

import (
	"errors"
	"fmt"
	"go_demo/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RegRequest struct {
	Name     string `json:"name" binding:"required,min=3,max=24"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=4,max=255"`
}

func (r *RegRequest) GetUser() models.User {
	return models.User{
		Name:     r.Name,
		Email:    r.Email,
		Password: r.Password,
		RoleID:   1,
	}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,max=255"`
}

func Authoriz(c *gin.Context, db *gorm.DB) error {
	no := "controllers.Auth.Authoriz"
	var requestData LoginRequest
	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errorValid": err.Error()})
		return nil
	}
	var user models.User
	result := db.Where("email = ?", requestData.Email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email is not exist"})
			return nil
		} else {
			return fmt.Errorf("FAIL %s: %w", no, result.Error)
		}
	}
	err := user.CheckPassword(requestData.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password is wrong"})
		return nil
	}

	var token models.Token
	resultToken := db.Where("user_agent = ? and user_id = ?", c.GetHeader("User-Agent"), user.ID).First(&token)
	if resultToken.Error != nil {
		if errors.Is(resultToken.Error, gorm.ErrRecordNotFound) {
			t, err := user.GenerateToken(72, c)
			if err != nil {
				return err
			}
			c.JSON(200, gin.H{"token": t})
			return nil
		} else {
			return resultToken.Error
		}
	}
	token.ExpiresAt = time.Now().Add(72 * time.Hour)
	resultToken = db.Save(&token)
	c.JSON(200, gin.H{"token": token.Token})
	if resultToken.Error != nil {
		return resultToken.Error
	}
	return nil
}

func Register(c *gin.Context, db *gorm.DB) error {
	var requestData RegRequest
	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "desc": "no validated"})
		return nil
	}

	user := requestData.GetUser()
	err := user.HashPassword()
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return fmt.Errorf("FAIL controllers.Auth.Register hashing: %s", err)

	}
	result := db.Create(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email is not unique"})
			return nil
		} else {
			c.Status(http.StatusInternalServerError)
			return fmt.Errorf("FAIL controllers.Auth.Register: %s", result.Error)
		}
	}
	token, err := user.GenerateToken(72, c)
	if err != nil {
		return err
	}
	c.JSON(200, gin.H{"token": token})
	return nil
}
