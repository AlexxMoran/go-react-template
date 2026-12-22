package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourorg/goapp/internal/auth"
	"github.com/yourorg/goapp/internal/notifications"
	"github.com/yourorg/goapp/internal/platform/config"
	"github.com/yourorg/goapp/internal/platform/health"
	"github.com/yourorg/goapp/internal/platform/jobs"
	"github.com/yourorg/goapp/internal/platform/mail"
	"github.com/yourorg/goapp/internal/user"
)

func RunWorker(ctx context.Context) (err error) {
	app, err := newApplication(ctx, "worker")
	if err != nil {
		return err
	}
	defer app.close()
	defer func() { logStop(app.logger, err) }()

	cfg, log, pool := app.cfg, app.logger, app.pool

	jobClient := jobs.NewClient(cfg.Redis)
	defer func() { _ = jobClient.Close() }()

	brokerProbe := jobs.NewBrokerProbe(cfg.Redis)
	defer func() { _ = brokerProbe.Close() }()

	worker := jobs.NewWorker(cfg.Redis, cfg.Jobs, log)
	RegisterJobHandlers(worker, cfg, log, pool, jobClient, mail.New(cfg.Mail, log))
	if err := worker.Start(); err != nil {
		return fmt.Errorf("start worker: %w", err)
	}

	healthServer := &http.Server{
		Addr:         cfg.Worker.Addr(),
		Handler:      newWorkerHealthHandler(pool, brokerProbe),
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	}

	failed := serveHTTP(healthServer)
	log.Info("worker started",
		"health_addr", cfg.Worker.Addr(),
		"concurrency", cfg.Jobs.Concurrency,
		"env", cfg.Env)

	select {
	case err := <-failed:
		worker.Stop()
		return fmt.Errorf("worker health server: %w", err)
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	// In-flight jobs drain before the health endpoint goes away, so an
	// orchestrator never sees a failing probe while work is still running.
	worker.Stop()

	if err := shutdownHTTP(healthServer, cfg.HTTP.ShutdownTimeout); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info("worker stopped cleanly")
	return nil
}

func RegisterJobHandlers(
	worker *jobs.Worker,
	cfg config.Config,
	log *slog.Logger,
	pool *pgxpool.Pool,
	jobClient *jobs.Client,
	mailer mail.Mailer,
) {
	notifications.RegisterJobHandlers(worker, mailer, log)

	notifier := notifications.NewEnqueuer(jobClient)
	userModule := user.New(pool)
	requestPasswordReset := auth.NewRequestPasswordReset(pool, auth.NewJWTManager(cfg.JWT), userModule, notifier, cfg.App.PublicURL)
	auth.RegisterJobHandlers(worker, requestPasswordReset, auth.NewTokenPurger(pool), log)
}

// The worker serves nothing but health, so it stays on net/http and keeps Gin
// out of a process that has no HTTP boundary of its own.
func newWorkerHealthHandler(pool *pgxpool.Pool, broker *jobs.BrokerProbe) http.Handler {
	checker := health.New()
	checker.Register("database", func(ctx context.Context) error { return pool.Ping(ctx) })
	checker.Register("redis", broker.Ping)

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+healthPath, workerLive)
	mux.HandleFunc("GET "+healthLivePath, workerLive)
	mux.HandleFunc("GET "+healthReadyPath, workerReady(checker))
	return mux
}

func workerLive(w http.ResponseWriter, _ *http.Request) {
	writeWorkerHealth(w, http.StatusOK, healthResponse{Status: "ok"})
}

func workerReady(checker *health.Checker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), healthCheckTimeout)
		defer cancel()

		ok, statuses := checker.Run(ctx)
		if !ok {
			writeWorkerHealth(w, http.StatusServiceUnavailable, healthResponse{Status: "unavailable", Checks: statuses})
			return
		}
		writeWorkerHealth(w, http.StatusOK, healthResponse{Status: "ok", Checks: statuses})
	}
}

func writeWorkerHealth(w http.ResponseWriter, status int, body healthResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
