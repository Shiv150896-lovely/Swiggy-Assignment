package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort           string
	PostgresDSN       string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	RedisTTLSeconds   int
	WorkerCount       int
	LLMTimeoutSeconds int
	OpenAIAPIKey      string
	OpenAIModel       string
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		AppPort:           getEnv("APP_PORT", "8080"),
		PostgresDSN:       getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/summarizer?sslmode=disable"),
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		RedisDB:           getEnvAsInt("REDIS_DB", 0),
		RedisTTLSeconds:   getEnvAsInt("REDIS_TTL_SECONDS", 3600),
		WorkerCount:       getEnvAsInt("WORKER_COUNT", 3),
		LLMTimeoutSeconds: getEnvAsInt("LLM_TIMEOUT_SECONDS", 20),
		OpenAIAPIKey:      getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:       getEnv("OPENAI_MODEL", "gpt-4o-mini"),
	}

	if cfg.WorkerCount <= 0 {
		cfg.WorkerCount = 1
	}

	if cfg.LLMTimeoutSeconds <= 0 {
		cfg.LLMTimeoutSeconds = 20
	}

	if cfg.RedisTTLSeconds <= 0 {
		cfg.RedisTTLSeconds = 3600
	}

	if cfg.PostgresDSN == "" {
		log.Fatal("POSTGRES_DSN is required")
	}

	return cfg
}

func getEnv(key, defaultVal string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultVal
	}
	return value
}

func getEnvAsInt(key string, defaultVal int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultVal
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultVal
	}
	return value
}
