package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr                string
	JWTSecret           []byte
	AccessTokenTTL      time.Duration
	RefreshTokenTTL     time.Duration
	SecureCookies       bool
	CORSOrigins         []string
	DatabaseURL         string
	RedisAddr           string
	RedisPassword       string
	RedisDB             int
	StripeSecretKey     string
	StripeWebhookSecret string
	FrontendURL         string
	StripeAPIVersion    string
}

func Load() (Config, error) {
	// Existing process variables take precedence over values in .env.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	accessTTL, err := parseDuration("ACCESS_TOKEN_TTL", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}
	refreshTTL, err := parseDuration("REFRESH_TOKEN_TTL", 7*24*time.Hour)
	if err != nil {
		return Config{}, err
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "development-only-change-this-secret"
	}
	secure, _ := strconv.ParseBool(os.Getenv("SECURE_COOKIES"))
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":3000"
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://base:base@127.0.0.1:5432/base?sslmode=disable"
	}
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "127.0.0.1:6379"
	}
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil {
		redisDB = 0
	}
	stripeSecretKey := os.Getenv("STRIPE_SECRET_KEY")
	stripeWebhookSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "https://localhost:5173"
	}
	stripeAPIVersion := os.Getenv("STRIPE_API_VERSION")
	if stripeAPIVersion == "" {
		stripeAPIVersion = "2024-06-20"
	}

	return Config{
		Addr:                addr,
		JWTSecret:           []byte(secret),
		AccessTokenTTL:      accessTTL,
		RefreshTokenTTL:     refreshTTL,
		SecureCookies:       secure,
		CORSOrigins:         parseList(os.Getenv("CORS_ORIGINS"), []string{"https://localhost:5173"}),
		DatabaseURL:         databaseURL,
		RedisAddr:           redisAddr,
		RedisPassword:       redisPassword,
		RedisDB:             redisDB,
		StripeSecretKey:     stripeSecretKey,
		StripeWebhookSecret: stripeWebhookSecret,
		FrontendURL:         frontendURL,
		StripeAPIVersion:    stripeAPIVersion,
	}, nil
}

func parseList(value string, fallback []string) []string {
	var items []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	if len(items) == 0 {
		return fallback
	}
	return items
}

func parseDuration(name string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", name, err)
	}
	return duration, nil
}
