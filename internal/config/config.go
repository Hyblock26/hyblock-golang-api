package config

import (
	"os"
	"strconv"
)

type Config struct {
	MongoURI   string
	RedisHost  string
	RedisPort  int
	RedisPass  string
	ServerPort int
	GoEnv      string
	LogLevel   string // debug, info, warn, error (default: info)
	LogFormat  string // json, text (default: text)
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
		MongoURI:   getEnv("MONGO_URI", ""),
		RedisHost:  getEnv("REDIS_HOST", "localhost"),
		RedisPort:  getEnvInt("REDIS_PORT", 6379),
		RedisPass:  getEnv("REDIS_PASS", ""),
		ServerPort: port,
		GoEnv:      getEnv("GO_ENV", "development"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
		LogFormat:  getEnv("LOG_FORMAT", "json"),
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
