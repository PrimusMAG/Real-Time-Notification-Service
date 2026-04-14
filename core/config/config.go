package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppName           string
	HTTPAddr          string
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	ShutdownTimeout   time.Duration
	PostgresURL       string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	JWTSecret         string
	CORSAllowedOrigin []string
	MaxWSPayloadBytes int64
	MaxWSPerUser      int
	IPRateLimitPerMin int
	WebhookTimeoutSec int
}

func Load() Config {
	return Config{
		AppName:           getEnv("APP_NAME", "notification-service"),
		HTTPAddr:          getEnv("HTTP_ADDR", ":8080"),
		ReadTimeout:       time.Duration(getEnvInt("READ_TIMEOUT_SEC", 15)) * time.Second,
		WriteTimeout:      time.Duration(getEnvInt("WRITE_TIMEOUT_SEC", 15)) * time.Second,
		ShutdownTimeout:   time.Duration(getEnvInt("SHUTDOWN_TIMEOUT_SEC", 30)) * time.Second,
		PostgresURL:       getEnv("POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable"),
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		RedisDB:           getEnvInt("REDIS_DB", 0),
		JWTSecret:         getEnv("JWT_SECRET", "change-me"),
		CORSAllowedOrigin: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		MaxWSPayloadBytes: int64(getEnvInt("MAX_WS_PAYLOAD_BYTES", 65536)),
		MaxWSPerUser:      getEnvInt("MAX_WS_PER_USER", 10),
		IPRateLimitPerMin: getEnvInt("IP_RATE_LIMIT_PER_MIN", 100),
		WebhookTimeoutSec: getEnvInt("WEBHOOK_TIMEOUT_SEC", 5),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func splitCSV(input string) []string {
	parts := strings.Split(input, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}
