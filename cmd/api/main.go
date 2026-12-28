package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/alex8obrien/flow/internal/auth"
	"github.com/alex8obrien/flow/internal/controller"
	"github.com/alex8obrien/flow/internal/db"
	"github.com/alex8obrien/flow/internal/environment"
	"github.com/alex8obrien/flow/internal/logger"
	"github.com/alex8obrien/flow/internal/repository"
	"github.com/alex8obrien/flow/internal/server"
	"github.com/alex8obrien/flow/internal/service"
	"github.com/alex8obrien/flow/internal/telemetry"
)

const timeout = 5 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("start up failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Setup environment
	if err := environment.InitEnv(".env"); err != nil {
		return err
	}

	// Setup logger
	logger.New(slog.LevelDebug, os.Stdout)

	// Setup context
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	// Setup Open Telemetry
	otelCfg, err := telemetry.Initialise(ctx, os.Getenv(environment.OtlpEndpoint))
	if err != nil {
		return fmt.Errorf("failed to initialise open telemetry: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if shutdownErr := otelCfg.Shutdown(shutdownCtx); shutdownErr != nil {
			slog.Error("otel shutdown failed", "error", shutdownErr)
		}
	}()

	// Define pool
	pool, err := db.NewPool(ctx, os.Getenv(environment.Dsn))
	if err != nil {
		return fmt.Errorf("failed to create db pool: %w", err)
	}
	defer pool.Close()

	// Create authentication verifier
	verifier, err := auth.NewRemoteVerifier(ctx, auth.RemoteConfig{
		IssuerURL:     os.Getenv(environment.JwtIssuerURL),
		JwksURL:       os.Getenv(environment.JwksURL),
		SigningMethod: os.Getenv(environment.JwtSigningMethod),
		AudienceURL:   os.Getenv(environment.JwtAudience),
	})
	if err != nil {
		return fmt.Errorf("failed to configure authentication: %w", err)
	}

	// Create application layers and middleware
	r := repository.NewLinkRepository(pool, otelCfg.Tracer("link-repository"))
	m := server.NewAuthMiddleware(*r, *verifier)
	s := service.NewLinkService(r, otelCfg.Tracer("link-service"))
	c := controller.NewController(s, otelCfg.Tracer("link-controller"), m.Middleware)

	// Split origins string
	oAll := os.Getenv(environment.AllowOrigins)
	o := strings.Split(oAll, " ")

	// Build server config
	srv := server.Config{
		OtelMiddleware: server.TelemetryMiddleware(
			server.NewEchoOtelConfig(otelCfg.TracerProvider),
		),
		Address:  os.Getenv(environment.Address),
		Origins:  o,
		CertPath: os.Getenv(environment.CertFile),
		KeyPath:  os.Getenv(environment.KeyFile),
	}

	// Create Echo server, define routes and start
	e := server.InitServer(srv)
	c.Routes(e)
	return srv.Start(ctx, e)
}
