package main

import (
	config "go_demo/internal"
	"go_demo/internal/global"
	"go_demo/internal/models"
	"go_demo/internal/routes"
	"go_demo/internal/storage"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	modeLocal = "local"
	modeProd  = "prod"
)

func main() {
	cfg := config.MustLoad()
	cfg.Print()
	global.Config = cfg

	logger := NewLogger(cfg.Mode)
	global.Logger = logger

	db, err := storage.ConnectDB(cfg)
	if err != nil {
		logger.Error("FAIL %w", err)
	}
	global.DB = db
	models.Migrate(db, logger)

	var wg sync.WaitGroup
	wg.Add(1)
	go RouterThread(&wg, cfg, db, logger)

	wg.Wait()
}

func NewLogger(mode string) *slog.Logger {
	var logger *slog.Logger
	switch mode {
	case modeLocal:
		logger = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case modeProd:
		logger = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}
	return logger
}

func RouterThread(wg *sync.WaitGroup, cfg *config.Config, db *gorm.DB, logger *slog.Logger) {
	defer wg.Done()

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "DELETE", "PUT", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "User-Agent", "Content-Length", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           4 * time.Hour,
	}))
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "greeting by api"})
	})
	routes.RegAuthRoutes(r, db, logger)
	routes.RegIsAuthRoutes(r, db, logger)
	routes.RegWebsockets(r, db, logger)

	r.Run()
}
