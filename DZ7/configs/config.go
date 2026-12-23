package config

import (
	"os"

	"github.com/joho/godotenv"
)

type AuthConfig struct {
	DSN            string
	JWT            string
	CodeServiceURL string
}
type CodeConfig struct {
	DSN    string
	APIKey string
}

type OrderConfig struct {
	DSN string
	JWT string
}

func LoadAuthConfig() *AuthConfig {
	_ = godotenv.Load()

	return &AuthConfig{
		DSN:            os.Getenv("AUTH_DSN"),
		JWT:            os.Getenv("JWT"),
		CodeServiceURL: "http://localhost:8082",
	}
}

func LoadCodeConfig() *CodeConfig {
	_ = godotenv.Load()

	return &CodeConfig{
		DSN:    os.Getenv("CODE_DSN"),
		APIKey: os.Getenv("API_KEY"),
	}
}

func LoadOrderConfig() *OrderConfig {
	_ = godotenv.Load()

	return &OrderConfig{
		DSN: os.Getenv("ORDER_DSN"),
		JWT: os.Getenv("JWT"),
	}
}
