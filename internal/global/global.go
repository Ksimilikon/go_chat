package global

import (
	config "go_demo/internal"
	"log/slog"

	"gorm.io/gorm"
)

var (
	Config *config.Config
	Logger *slog.Logger
	DB     *gorm.DB
)
