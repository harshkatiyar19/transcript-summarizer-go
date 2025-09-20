package envVar

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT         string
	DbUrl        string
	GeminiApiKey string
	MODELS       string
}

func LoadConfig() Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, relying on environment variables")
	}

	return Config{
		PORT:         getEnv("PORT", "8080"),
		DbUrl:        getEnv("DB_URL", "sqlite://albums.db"),
		GeminiApiKey: getEnv("GEMINI_API_KEY", "AIzaSyDBR2iLnHsAga3UEtD8zvQdQXUjC-HR1dk"),
		MODELS:       getEnv("MODELS", "gemini-2.5-flash"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
