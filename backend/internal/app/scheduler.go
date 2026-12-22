package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/yourorg/goapp/internal/auth"
	"github.com/yourorg/goapp/internal/platform/health"
	"github.com/yourorg/goapp/internal/platform/jobs"
)

// Periodic tasks are owned by this process alone, deployed as a single replica.
// Running it alongside the workers would give every replica its own scheduler,
// and asynq offers no coordination between them.
func RunScheduler(ctx context.Context) (err error) {
	cfg, log, tracker, err := loadConfigAndLogger("scheduler")
	if err != nil {
		return err
	}
	defer tracker.Flush()
	defer func() { logStop(log, err) }()

	brokerProbe := jobs.NewBrokerProbe(cfg.Redis)
	defer func() { _ = brokerProbe.Close() }()

	scheduler := jobs.NewScheduler(cfg.Redis, log)
	if err := auth.RegisterPeriodicJobs(scheduler); err != nil {
		return fmt.Errorf("register auth periodic jobs: %w", err)
	}
	if err := scheduler.Start(); err != nil {
		return err
	}

	healthServer := &http.Server{
		Addr:         cfg.Scheduler.Addr(),
		Handler:      newSchedulerHealthHandler(brokerProbe),
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	}

	failed := serveHTTP(healthServer)
	log.Info("scheduler process started", "health_addr", cfg.Scheduler.Addr(), "env", cfg.Env)

	select {
	case err := <-failed:
		scheduler.Stop()
		return fmt.Errorf("scheduler health server: %w", err)
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	scheduler.Stop()

	if err := shutdownHTTP(healthServer, cfg.HTTP.ShutdownTimeout); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info("scheduler stopped cleanly")
	return nil
}

// The scheduler only enqueues, so Redis is the single dependency its readiness
// can meaningfully report on.
func newSchedulerHealthHandler(broker *jobs.BrokerProbe) http.Handler {
	checker := health.New()
	checker.Register("redis", broker.Ping)

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+healthPath, schedulerLive)
	mux.HandleFunc("GET "+healthLivePath, schedulerLive)
	mux.HandleFunc("GET "+healthReadyPath, schedulerReady(checker))
	return mux
}

func schedulerLive(w http.ResponseWriter, _ *http.Request) {
	writeSchedulerHealth(w, http.StatusOK, healthResponse{Status: "ok"})
}

func schedulerReady(checker *health.Checker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), healthCheckTimeout)
		defer cancel()

		ok, statuses := checker.Run(ctx)
		if !ok {
			writeSchedulerHealth(w, http.StatusServiceUnavailable, healthResponse{Status: "unavailable", Checks: statuses})
			return
		}
		writeSchedulerHealth(w, http.StatusOK, healthResponse{Status: "ok", Checks: statuses})
	}
}

func writeSchedulerHealth(w http.ResponseWriter, status int, body healthResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
