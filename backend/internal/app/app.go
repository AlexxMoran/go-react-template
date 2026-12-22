package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourorg/goapp/internal/platform/config"
	"github.com/yourorg/goapp/internal/platform/database"
	"github.com/yourorg/goapp/internal/platform/errortracking"
	"github.com/yourorg/goapp/internal/platform/logger"
)

const healthCheckTimeout = 2 * time.Second

type application struct {
	cfg     config.Config
	logger  *slog.Logger
	tracker *errortracking.Tracker
	pool    *pgxpool.Pool
}

// The scheduler needs no database, so loading the two process-wide essentials is
// separate from opening a pool.
// The process name tags every reported error. Call Flush on the tracker before
// exiting so the last reports are not lost.
func loadConfigAndLogger(process string) (config.Config, *slog.Logger, *errortracking.Tracker, error) {
	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, nil, nil, fmt.Errorf("load config: %w", err)
	}
	tracker, err := errortracking.New(cfg.ErrorTracking, cfg.Env, process)
	if err != nil {
		return config.Config{}, nil, nil, fmt.Errorf("start error tracking: %w", err)
	}
	base := logger.New(cfg.Env, cfg.Log.Level)
	return cfg, slog.New(tracker.Handler(base.Handler())), tracker, nil
}

func newApplication(ctx context.Context, process string) (*application, error) {
	cfg, log, tracker, err := loadConfigAndLogger(process)
	if err != nil {
		return nil, err
	}

	pool, err := database.Connect(ctx, cfg.DB)
	if err != nil {
		err = fmt.Errorf("connect database: %w", err)
		logStop(log, err)
		tracker.Flush()
		return nil, err
	}

	return &application{cfg: cfg, logger: log, tracker: tracker, pool: pool}, nil
}

// A process that stops on an error logs it before the tracker is flushed, so a
// crash loop after a deploy is reported and not only printed by main.
func logStop(log *slog.Logger, err error) {
	if err == nil {
		return
	}
	log.Error("process stopped", slog.String("event", "process_stopped"), slog.String("error.message", err.Error()))
}

func (a *application) close() {
	a.pool.Close()
	a.tracker.Flush()
}

func serveHTTP(srv *http.Server) <-chan error {
	failed := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
	}()
	return failed
}

func shutdownHTTP(srv *http.Server, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return srv.Shutdown(ctx)
}
