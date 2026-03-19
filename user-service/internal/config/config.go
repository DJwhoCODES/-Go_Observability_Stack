package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GRPCPort string
}

func Load() *Config {
	err := godotenv.Load()

	if err != nil {
		fmt.Println("Error loading .env file")
	}

	return &Config{
		GRPCPort: getEnv("GRPC_PORT", "50051"),
	}
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
