package storage

import (
	"errors"
	"fmt"
	config "go_demo/internal"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(cfg *config.Config) (*gorm.DB, error) {
	switch cfg.Storage.Driver {
	case config.DriverPostgres:
		dsn := fmt.Sprintf(`host=%s user=%s password=%s dbname=%s port=%d sslmode=%s`, cfg.Storage.Address, cfg.Storage.UserName, cfg.Storage.Password,
			cfg.Storage.NameDB, cfg.Storage.Port, "disable")
		fmt.Println("dsn:", dsn)
		connect, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", "storage.ConnectDB", err)
		}
		return connect, nil
	default:
		return nil, errors.New("driver db not found")
	}
}
