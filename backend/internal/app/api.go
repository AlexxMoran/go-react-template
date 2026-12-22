package app

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yourorg/goapp/internal/platform/jobs"
	"github.com/yourorg/goapp/internal/platform/ratelimit"
)

func RunAPI(ctx context.Context) (err error) {
	app, err := newApplication(ctx, "api")
	if err != nil {
		return err
	}
	defer app.close()
	defer func() { logStop(app.logger, err) }()

	cfg, log := app.cfg, app.logger

	jobClient := jobs.NewClient(cfg.Redis)
	defer func() { _ = jobClient.Close() }()

	limiter := ratelimit.New(cfg.Redis)
	defer func() { _ = limiter.Close() }()

	shuttingDown := make(chan struct{})
	srv := &http.Server{
		Addr:         cfg.HTTP.Addr(),
		Handler:      NewServer(cfg, log, app.pool, jobClient, limiter, shuttingDown),
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	}
	srv.RegisterOnShutdown(func() { close(shuttingDown) })

	failed := serveHTTP(srv)
	log.Info("http server listening", "addr", cfg.HTTP.Addr(), "env", cfg.Env)

	select {
	case err := <-failed:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	if err := shutdownHTTP(srv, cfg.HTTP.ShutdownTimeout); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info("api stopped cleanly")
	return nil
}
