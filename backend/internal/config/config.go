package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port        string
	DatabaseURL string
	// RedisURL carries realtime events between processes (internal/realtime).
	RedisURL  string
	JWTSecret string
	JWTTTL    time.Duration
	UploadDir string
	// FrontendURL is where the payment provider sends the user back after
	// checkout (success and cancel pages).
	FrontendURL string
	// CORSOrigins are the exact browser origins allowed to call the API
	// cross-origin (comma-separated CORS_ORIGINS). Empty: same-origin only.
	CORSOrigins []string
	Stripe      StripeConfig
}

type StripeConfig struct {
	SecretKey     string
	WebhookSecret string
	// APIBase overrides api.stripe.com, e.g. http://localhost:4000 for the
	// local emulator (npx emulate --service stripe). Empty means real Stripe.
	APIBase   string
	ProductID string
	Currency  string
	// SimulateRefunds skips the refunds API and treats every refund as
	// successful. The emulator has no refunds endpoint, so it needs this on.
	SimulateRefunds bool
}

func Load() (Config, error) {
	cfg := Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		UploadDir:   getEnv("UPLOAD_DIR", "./uploads"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5173"),
		CORSOrigins: strings.FieldsFunc(os.Getenv("CORS_ORIGINS"), func(r rune) bool { return r == ',' || r == ' ' }),
		Stripe: StripeConfig{
			SecretKey:     os.Getenv("STRIPE_SECRET_KEY"),
			WebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
			APIBase:       os.Getenv("STRIPE_API_BASE"),
			ProductID:     os.Getenv("STRIPE_PRODUCT_ID"),
			Currency:      getEnv("STRIPE_CURRENCY", "idr"),
		},
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.RedisURL == "" {
		return Config{}, fmt.Errorf("REDIS_URL is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required")
	}

	ttl, err := time.ParseDuration(getEnv("JWT_TTL", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid JWT_TTL: %w", err)
	}
	cfg.JWTTTL = ttl

	for key, v := range map[string]string{
		"STRIPE_SECRET_KEY":     cfg.Stripe.SecretKey,
		"STRIPE_WEBHOOK_SECRET": cfg.Stripe.WebhookSecret,
		"STRIPE_PRODUCT_ID":     cfg.Stripe.ProductID,
	} {
		if v == "" {
			return Config{}, fmt.Errorf("%s is required", key)
		}
	}

	simulateRefunds, err := strconv.ParseBool(getEnv("STRIPE_SIMULATE_REFUNDS", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid STRIPE_SIMULATE_REFUNDS: %w", err)
	}
	cfg.Stripe.SimulateRefunds = simulateRefunds

	return cfg, nil
}

func (c Config) Addr() string {
	return ":" + c.Port
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
