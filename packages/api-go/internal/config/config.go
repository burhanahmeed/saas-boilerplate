package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppName            string
	AppPort            string
	AppEnv             string
	DatabaseURL        string
	RedisURL           string
	RedisPassword      string
	JWTSecret          string
	CORSAllowedOrigins string
	InternalAPIKey     string
	RateLimitRequests  int
	RateLimitWindow    time.Duration
}

func New() *Config {
	return &Config{
		AppName:            getEnv("APP_NAME", "SaaS Boilerplate API"),
		AppPort:            getEnv("APP_PORT", "3002"),
		AppEnv:             getEnv("APP_ENV", "development"),
		DatabaseURL:        buildDatabaseURL(),
		RedisURL:           getEnv("REDIS_URL", "localhost:6379"),
		RedisPassword:      getEnv("REDIS_PASSWORD", ""),
		JWTSecret:          getEnv("JWT_SECRET", "change-this-secret-in-production"),
		CORSAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000"),
		InternalAPIKey:     getEnv("INTERNAL_API_KEY", ""),
		RateLimitRequests:  getEnvAsInt("RATE_LIMIT_REQUESTS", 100),
		RateLimitWindow:    getEnvAsDuration("RATE_LIMIT_WINDOW", 60*time.Second),
	}
}

func buildDatabaseURL() string {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "saas_user")
	password := getEnv("DB_PASSWORD", "saas_pass")
	name := getEnv("DB_NAME", "saas_db")
	sslMode := getEnv("DB_SSL_MODE", "disable")

	return "host=" + host + " port=" + port + " user=" + user + " password=" + password + " dbname=" + name + " sslmode=" + sslMode
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
