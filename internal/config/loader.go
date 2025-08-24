package config

import (
	"log"
	"os"
	"todoapp/internal/logger"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Logger   `yaml:"logger"`
	Server   `yaml:"server"`
	DataBase `yaml:"database"`
}

type Logger struct {
	Level logger.LogLevel `yaml:"level"`
}
type Server struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}
type DataBase struct {
	Driver   string `yaml:"driver"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password" env:"DB_PASSWORD"`
	Name     string `yaml:"name"`
}

func LoadConfig() *Config {
	_ = godotenv.Load("configs/.env")
	pathStr := os.Getenv("CONFIG_PATH")
	if pathStr == "" {
		log.Fatal("CONFIG_PATH not found")
	}

	_, err := os.Stat(pathStr)
	if os.IsNotExist(err) {
		log.Fatalf("config file not exist: %s", pathStr)
	}

	var cfg Config

	err = cleanenv.ReadConfig(pathStr, &cfg)
	if err != nil {
		log.Fatalf("cannot read config: %s", err)
	}

	return &cfg
}
