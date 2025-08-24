package models

import (
	"log/slog"
	"time"

	"gorm.io/gorm"
)

const (
	TableUsers       = "users"
	TableRole        = "roles"
	TableChat        = "chats"
	TableUserHasChat = "user_has_chat"
	TableMessage     = "messages"
)

// TODO: spread structs to files by the module

type Role struct {
	gorm.Model
	Name string
}

type Chat struct {
	gorm.Model
	Name string

	Users []*User `gorm:"many2many:user_has_chat;"`
}

type Message struct {
	gorm.Model
	Message string `gorm:"not null"`
	UserID  uint
	ChatID  uint

	Chat *Chat
	User *User
}

type Token struct {
	gorm.Model
	UserID    uint
	Token     string    `gorm:"not null;uniqueIndex"`
	ExpiresAt time.Time `gorm:"not null"`
	IsRevoked bool      `gorm:"default:false"`
	IPAdress  string
	UserAgent string

	User *User
}

func Migrate(db *gorm.DB, logger *slog.Logger) {
	if err := db.AutoMigrate(&Role{}, &User{}, &Chat{}, &Message{}, &Token{}); err != nil {
		logger.Error("FAIL migrate: %w", err)
		return
	}

	// TODO: need add constraints/may add constraints

	logger.Info("Migration complete")
}
func (Role) TableName() string    { return TableRole }
func (Chat) TableName() string    { return TableChat }
func (Message) TableName() string { return TableMessage }
