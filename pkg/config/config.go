package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServiceName     string
	Environment     string
	HTTPPort        string
	DatabaseURL     string
	RedisAddr       string
	RedisPassword   string
	RedisDB         int
	KafkaBrokers    []string
	KafkaClientID   string
	MetricsPath     string
	MetricsPort     string
	RequestTimeout  time.Duration
	JWTSecret       string
	AuthServiceURL  string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

func Load() (*Config, error) {
	timeout, err := parseDuration(getenv("REQUEST_TIMEOUT", "30s"))
	if err != nil {
		return nil, err
	}

	redisDB, err := parseInt(getenv("REDIS_DB", "0"))
	if err != nil {
		return nil, err
	}

	return &Config{
		ServiceName:     getenv("SERVICE_NAME", "nexusurl"),
		Environment:     getenv("ENVIRONMENT", "development"),
		HTTPPort:        getenv("HTTP_PORT", "8080"),
		DatabaseURL:     getenv("DATABASE_URL", "postgres://localhost:5432/nexusurl?sslmode=disable"),
		RedisAddr:       getenv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:   getenv("REDIS_PASSWORD", ""),
		RedisDB:         redisDB,
		KafkaBrokers:    splitList(getenv("KAFKA_BROKERS", "localhost:9092")),
		KafkaClientID:   getenv("KAFKA_CLIENT_ID", "nexusurl"),
		MetricsPath:     getenv("METRICS_PATH", "/metrics"),
		MetricsPort:     getenv("METRICS_PORT", "8080"),
		RequestTimeout:   timeout,
		JWTSecret:        getenv("JWT_SECRET", "nexusurl-secret"),
		AuthServiceURL:   getenv("AUTH_SERVICE_URL", "http://auth-service:8081"),
		AccessTokenTTL:   mustParseDuration(getenv("ACCESS_TOKEN_TTL", "15m")),
		RefreshTokenTTL:  mustParseDuration(getenv("REFRESH_TOKEN_TTL", "168h")),
	}, nil
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func parseDuration(value string) (time.Duration, error) {
	if value == "" {
		return 0, nil
	}
	return time.ParseDuration(value)
}

func parseInt(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q: %w", value, err)
	}
	return parsed, nil
}

func mustParseDuration(value string) time.Duration {
	duration, err := parseDuration(value)
	if err != nil {
		panic(err)
	}
	return duration
}

func splitList(value string) []string {
	values := strings.Split(value, ",")
	out := make([]string, 0, len(values))
	for _, item := range values {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
