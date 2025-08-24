package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

const (
	DriverSqlite   = "sqlite3"
	DriverPostgres = "postgres"
	DriverMySQL    = "mysql"
)

type Config struct {
	Mode       string `yaml:"mode" env-required:"true"`
	SecretKey  string `yaml:"secret_key" env-required:"true"`
	Storage    `yaml:"storage" env-required:"true"`
	HTTPServer `yaml:"http_server" env-required:"true"`
}

type Storage struct {
	Driver   string `yaml:"driver" env-required:"true"`
	Address  string `yaml:"address" env-default:"127.0.0.1"`
	Port     int    `yaml:"port" env-default:3456`
	NameDB   string `yaml:"name_db" env-required:"true"`
	UserName string `yaml:"user_name" env-required:"true"`
	Password string `yaml:"password" env-default:""`
}

type HTTPServer struct {
	Address     string        `yaml:"address" env-default:"127.0.0.1:8080"`
	Timeout     time.Duration `yaml:"timeout" env-default:"4s"`
	TimeoutIdle time.Duration `yaml:"timeout_idle" env-default:"60s"`
}

func MustLoad() *Config {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	fmt.Println("current dir: ", wd)
	cfgPath := "./config/env.yaml"
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		log.Fatalf("env file not found: %s", cfgPath)
	}
	var cfg Config
	if err := cleanenv.ReadConfig(cfgPath, &cfg); err != nil {
		log.Fatalf("fail read env: %s", err)
	}
	return &cfg
}

func (c *Config) Print() {
	fmt.Printf("%+v\n", c)
}
