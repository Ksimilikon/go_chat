package models

import (
	"errors"
	"fmt"
	"go_demo/internal/global"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `gorm:"size:255;not null"`
	Email    string `gorm:"size:255;uniqueIndex;not null"`
	Password string `gorm:"size:255;not null"`
	RoleID   uint   `gorm:"default:1"`

	Role   *Role   `gorm:"foreignKey:RoleID"`
	Chats  []*Chat `gorm:"many2many:user_has_chat;"`
	Tokens []*Token
}

func (User) TableName() string { return TableUsers }

func (u *User) HashPassword() error {
	bytes, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("FAIL models.User.HashPassword: %w", err)
	}
	u.Password = string(bytes)
	return nil
}

func (u *User) CheckPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
}

func (u *User) GenerateToken(hours int, ctx *gin.Context) (string, error) {
	no := "models.User.GenerateToken"
	expiresAt := time.Now().Add(time.Duration(hours) * time.Hour)

	if u.ID == 0 {
		return "", errors.New("models.User.GenerateToken: user not exist")
	}
	payload := jwt.MapClaims{
		"sub": u.ID,
		"exp": expiresAt.Unix(),
	}
	jwtSecretKey := []byte(global.Config.SecretKey)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, payload)
	t, err := token.SignedString(jwtSecretKey)
	if err != nil {
		return "", fmt.Errorf("FAIl %s: %w", no, err)
	}
	tokenCreate := Token{
		UserID:    u.ID,
		Token:     t,
		ExpiresAt: expiresAt,
		IsRevoked: false,
		IPAdress:  ctx.ClientIP(),
		UserAgent: ctx.GetHeader("User-Agent"),
	}
	global.DB.Create(&tokenCreate)
	return t, nil
}
