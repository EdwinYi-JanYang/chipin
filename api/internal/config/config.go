package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv                    string
	AppAddr                   string
	PublicAppOrigin           string
	PostgresDSN               string
	RedisAddr                 string
	RedisPass                 string
	SessionTTL                time.Duration
	GoogleClientID            string
	GoogleClientSecret        string
	GoogleRedirectURL         string
	GoogleAuthSuccessRedirect string
	GoogleAuthFailureRedirect string
	UploadDir                 string
	FXBaseURL                 string
	AgentAuthRegistrationTTL  time.Duration
	E2EAuthSecret             string
	LocalAuthBypass           bool
	OtelEnabled               bool
}

func Load() (Config, error) {
	_ = godotenv.Load()

	appEnv := getEnv("APP_ENV", "development")

	localAuthBypass, err := strconv.ParseBool(getEnv("LOCAL_AUTH_BYPASS", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("parse LOCAL_AUTH_BYPASS: %w", err)
	}
	if localAuthBypass && appEnv == "production" {
		return Config{}, fmt.Errorf("LOCAL_AUTH_BYPASS is not allowed when APP_ENV is production")
	}

	sessionTTL, err := time.ParseDuration(getEnv("SESSION_TTL", "168h"))
	if err != nil {
		return Config{}, err
	}

	otelEnabled, err := strconv.ParseBool(getEnv("OTEL_ENABLED", "false"))
	if err != nil {
		return Config{}, err
	}

	agentAuthRegistrationTTL, err := time.ParseDuration(getEnv("AGENT_AUTH_REGISTRATION_TTL", "24h"))
	if err != nil {
		return Config{}, err
	}

	postgresDSN := getEnv("DATABASE_URL", "")
	if postgresDSN == "" {
		postgresDSN = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=%s",
			getEnv("POSTGRES_USER", "chipin"),
			getEnv("POSTGRES_PASSWORD", "chipin"),
			getEnv("POSTGRES_HOST", "localhost"),
			getEnv("POSTGRES_PORT", "54329"),
			getEnv("POSTGRES_DB", "chipin"),
			getEnv("POSTGRES_SSLMODE", "disable"),
		)
	}

	return Config{
		AppEnv:                    appEnv,
		AppAddr:                   getEnv("APP_ADDR", ":8080"),
		PublicAppOrigin:           getEnv("PUBLIC_APP_ORIGIN", ""),
		PostgresDSN:               postgresDSN,
		RedisAddr:                 getEnv("REDIS_ADDR", "localhost:63799"),
		RedisPass:                 getEnv("REDIS_PASSWORD", ""),
		SessionTTL:                sessionTTL,
		GoogleClientID:            getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:        getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:         getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/v1/auth/google/callback"),
		GoogleAuthSuccessRedirect: getEnv("GOOGLE_AUTH_SUCCESS_REDIRECT", "http://localhost:5173/auth/callback"),
		GoogleAuthFailureRedirect: getEnv("GOOGLE_AUTH_FAILURE_REDIRECT", "http://localhost:5173/auth/callback"),
		UploadDir:                 getEnv("UPLOAD_DIR", "./data/uploads"),
		FXBaseURL:                 getEnv("FX_BASE_URL", "https://api.frankfurter.dev"),
		AgentAuthRegistrationTTL:  agentAuthRegistrationTTL,
		E2EAuthSecret:             getEnv("E2E_AUTH_SECRET", ""),
		LocalAuthBypass:           localAuthBypass,
		OtelEnabled:               otelEnabled,
	}, nil
}

func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
