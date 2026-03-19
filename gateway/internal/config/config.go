package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort        string
	UserServiceAddr string
}

func Load() *Config {
	err := godotenv.Load()

	if err != nil {
		fmt.Println("Error loading .env file")
	}

	return &Config{
		HTTPPort:        getEnv("HTTP_PORT", "8080"),
		UserServiceAddr: getEnv("USER_SERVICE_ADDR", "localhost:50051"),
	}
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
