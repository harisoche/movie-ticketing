package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName     string
	AppEnv      string
	AppPort     string
	AppTimezone string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	DatabaseURL string

	JWTSecret              string
	JWTIssuer              string
	JWTAccessTokenTTL      time.Duration
	OrderExpirationMinutes int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	ttlMinutes, err := strconv.Atoi(getEnv("JWT_ACCESS_TOKEN_TTL_MINUTES", "1440"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_ACCESS_TOKEN_TTL_MINUTES: %w", err)
	}

	orderExp, err := strconv.Atoi(getEnv("ORDER_EXPIRATION_MINUTES", "30"))
	if err != nil {
		return nil, fmt.Errorf("invalid ORDER_EXPIRATION_MINUTES: %w", err)
	}

	cfg := &Config{
		AppName:     getEnv("APP_NAME", "ticketing-api"),
		AppEnv:      getEnv("APP_ENV", "local"),
		AppPort:     getEnv("APP_PORT", getEnv("PORT", "8080")),
		AppTimezone: getEnv("APP_TIMEZONE", "UTC"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "ticketing_user"),
		DBPassword: getEnv("DB_PASSWORD", "ticketing_password"),
		DBName:     getEnv("DB_NAME", "ticketing_db"),
		DBSSLMode:  getEnv("DB_SSL_MODE", "disable"),

		DatabaseURL: getEnv("DATABASE_URL", ""),

		JWTSecret:              getEnv("JWT_SECRET", "change-this-secret-in-local-development"),
		JWTIssuer:              getEnv("JWT_ISSUER", "ticketing-api"),
		JWTAccessTokenTTL:      time.Duration(ttlMinutes) * time.Minute,
		OrderExpirationMinutes: orderExp,
	}

	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = buildDSN(cfg)
	}

	return cfg, nil
}

// buildDSN composes a Postgres DSN from individual DB_* env vars. When DB_HOST
// is an absolute path (e.g. Cloud SQL's `/cloudsql/<conn>` Unix socket), it is
// passed via the `host=` query parameter instead of the URL authority.
func buildDSN(cfg *Config) string {
	user := url.UserPassword(cfg.DBUser, cfg.DBPassword)
	if strings.HasPrefix(cfg.DBHost, "/") {
		q := url.Values{}
		q.Set("host", cfg.DBHost)
		q.Set("sslmode", cfg.DBSSLMode)
		return fmt.Sprintf("postgres://%s@/%s?%s", user, cfg.DBName, q.Encode())
	}
	return fmt.Sprintf(
		"postgres://%s@%s:%s/%s?sslmode=%s",
		user, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
