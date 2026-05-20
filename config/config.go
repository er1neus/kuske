package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	JWTSecret      string
	Addr           string
	TelegramToken  string
	TelegramChatID string
	BotUsername    string
	APIBaseURL     string
	InternalToken  string
	AdminChatID    string
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		DatabaseURL:    mustGet("DATABASE_URL"),
		JWTSecret:      mustGet("JWT_SECRET"),
		Addr:           getOrDefault("APP_ADDR", ":8080"),
		TelegramToken:  mustGet("TELEGRAM_TOKEN"),
		TelegramChatID: getOrDefault("TELEGRAM_CHAT_ID", ""),
		BotUsername:    mustGet("BOT_USERNAME"),
		APIBaseURL:     getOrDefault("API_BASE_URL", "http://localhost:8080"),
		InternalToken:  getOrDefault("INTERNAL_API_TOKEN", "dev-internal-token"),
		AdminChatID:    getOrDefault("ADMIN_TELEGRAM_CHAT_ID", ""),
	}
}

func LoadAPI() *Config {
	_ = godotenv.Load()
	return &Config{
		DatabaseURL:   mustGet("DATABASE_URL"),
		JWTSecret:     mustGet("JWT_SECRET"),
		Addr:          getOrDefault("APP_ADDR", ":8080"),
		BotUsername:   mustGet("BOT_USERNAME"),
		InternalToken: getOrDefault("INTERNAL_API_TOKEN", "dev-internal-token"),
	}
}

func LoadBot() *Config {
	_ = godotenv.Load()
	return &Config{
		TelegramToken: mustGet("TELEGRAM_TOKEN"),
		APIBaseURL:    getOrDefault("API_BASE_URL", "http://localhost:8080"),
		InternalToken: getOrDefault("INTERNAL_API_TOKEN", "dev-internal-token"),
		AdminChatID:   getOrDefault("ADMIN_TELEGRAM_CHAT_ID", ""),
	}
}

func mustGet(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("env variable %s is required", key)
	}
	return v
}

func getOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
