package config

import (
	"os"
	"strconv"
)

// Config holds application configuration (env-based, same as Python settings).
type Config struct {
	MongoURI        string
	RedisHost       string
	RedisPort       int
	RedisPass       string
	ServerPort      int
	ProductsBaseURL string // optional; for profilesTool and positionHeatmap proxy
}

// Load reads config from environment.
func Load() (*Config, error) {
	port := 5000
	if p := os.Getenv("PORT"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			port = v
		}
	}
	return &Config{
		MongoURI:        getEnv("MONGO_URI", ""),
		RedisHost:       getEnv("REDIS_HOST", "localhost"),
		RedisPort:       getEnvInt("REDIS_PORT", 6379),
		RedisPass:       getEnv("REDIS_PASS", ""),
		ServerPort:      port,
		ProductsBaseURL: getEnv("PRODUCTS_BASE_URL", ""),
	}, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultVal
}
