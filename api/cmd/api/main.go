package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pl3lee/chipin/api/internal/api"
	"github.com/pl3lee/chipin/api/internal/config"
	ratelimitgateway "github.com/pl3lee/chipin/api/internal/gateway/ratelimit"
	"github.com/pl3lee/chipin/api/internal/observability"
	agentauthrepo "github.com/pl3lee/chipin/api/internal/repository/agent_auth"
	apikeyrepo "github.com/pl3lee/chipin/api/internal/repository/api_key"
	repositorydb "github.com/pl3lee/chipin/api/internal/repository/db"
	sqlc "github.com/pl3lee/chipin/api/internal/repository/db/sqlc"
	sessionrepo "github.com/pl3lee/chipin/api/internal/repository/session"
	userrepo "github.com/pl3lee/chipin/api/internal/repository/user"
	agentauthservice "github.com/pl3lee/chipin/api/internal/service/agent_auth"
	authservice "github.com/pl3lee/chipin/api/internal/service/auth"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	shutdown, err := observability.Setup(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	exitCode := 0
	if err := run(ctx, cfg); err != nil && err != http.ErrServerClosed {
		slog.Error("api stopped", "error", err)
		exitCode = 1
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown observability: %v", err)
		if exitCode == 0 {
			exitCode = 1
		}
	}

	os.Exit(exitCode)
}

func run(ctx context.Context, cfg config.Config) error {
	poolConfig, err := pgxpool.ParseConfig(cfg.PostgresDSN)
	if err != nil {
		return err
	}
	if cfg.OtelEnabled {
		poolConfig.ConnConfig.Tracer = otelpgx.NewTracer()
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return err
	}
	defer pool.Close()
	if cfg.OtelEnabled {
		if err := otelpgx.RecordStats(pool); err != nil {
			slog.Warn("record postgres stats failed", "error", err)
		}
	}

	queries := sqlc.New(pool)
	redisClient := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPass})
	defer func() { _ = redisClient.Close() }()
	if cfg.OtelEnabled {
		if err := redisotel.InstrumentTracing(redisClient); err != nil {
			slog.Warn("instrument redis tracing failed", "error", err)
		}
		if err := redisotel.InstrumentMetrics(redisClient); err != nil {
			slog.Warn("instrument redis metrics failed", "error", err)
		}
	}

	transactor := repositorydb.NewPgxTransactor(pool)
	userRepository := userrepo.NewUserRepository(queries, transactor)
	sessionRepository := sessionrepo.NewSessionRepository(redisClient)
	apiKeyRepository := apikeyrepo.NewAPIKeyRepository(queries)
	authSvc := authservice.NewAuthService(userRepository, apiKeyRepository, sessionRepository, cfg.SessionTTL)
	var localSession api.LocalSessionCreator
	if cfg.LocalAuthBypass {
		localBypassSvc := authservice.NewLocalBypassService(userRepository, sessionRepository, cfg.SessionTTL)
		bypassUser, err := localBypassSvc.EnsureUser(ctx)
		if err != nil {
			return fmt.Errorf("ensure local auth bypass user: %w", err)
		}
		slog.Warn("local auth bypass enabled", "user_id", bypassUser.ID, "email", bypassUser.Email)
		localSession = localBypassSvc
	}

	agentAuthRepository := agentauthrepo.NewAgentAuthRepository(queries, transactor)
	agentAuthSvc := agentauthservice.NewAgentAuthService(
		agentAuthRepository,
		agentAuthRepository,
		apiKeyRepository,
		ratelimitgateway.NewRedisRateLimiter(redisClient),
		cfg.AgentAuthRegistrationTTL,
	)

	handler := api.New(cfg, api.Dependencies{
		AuthService:      authSvc,
		AgentAuthService: agentAuthSvc,
		LocalSession:     localSession,
	})
	slog.Info("api listening", "addr", cfg.AppAddr)
	return http.ListenAndServe(cfg.AppAddr, handler)
}
