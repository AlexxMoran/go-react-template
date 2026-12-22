package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"

	"github.com/yourorg/goapp/internal/platform/config"
)

func redisOpt(cfg config.RedisConfig) asynq.RedisClientOpt {
	return asynq.RedisClientOpt{Addr: cfg.Addr, Password: cfg.Password, DB: cfg.DB}
}

type Client struct {
	c *asynq.Client
}

func NewClient(cfg config.RedisConfig) *Client {
	return &Client{c: asynq.NewClient(redisOpt(cfg))}
}

func (c *Client) Enqueue(ctx context.Context, task *asynq.Task, opts ...asynq.Option) error {
	_, err := c.c.EnqueueContext(ctx, task, opts...)
	return err
}

func (c *Client) Close() error { return c.c.Close() }

const probeTimeout = time.Second

type BrokerProbe struct {
	client *redis.Client
}

// asynq's Inspector exposes no context-aware call, so readiness talks to Redis
// directly. This client is only ever used for probing, which is why it fails
// fast instead of inheriting the broker's retry and timeout budget: a readiness
// check that outlives its own deadline is worse than one that reports a miss.
func NewBrokerProbe(cfg config.RedisConfig) *BrokerProbe {
	return &BrokerProbe{client: redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  probeTimeout,
		ReadTimeout:  probeTimeout,
		WriteTimeout: probeTimeout,
		MaxRetries:   -1,
	})}
}

func (p *BrokerProbe) Ping(ctx context.Context) error {
	return p.client.Ping(ctx).Err()
}

func (p *BrokerProbe) Close() error { return p.client.Close() }

type Worker struct {
	server *asynq.Server
	mux    *asynq.ServeMux
	logger *slog.Logger
}

func NewWorker(cfg config.RedisConfig, jobsCfg config.JobsConfig, logger *slog.Logger) *Worker {
	return &Worker{
		server: asynq.NewServer(redisOpt(cfg), asynq.Config{
			Concurrency:  jobsCfg.Concurrency,
			Logger:       slogAdapter{logger},
			ErrorHandler: asynq.ErrorHandlerFunc(reportTaskFailure(logger)),
		}),
		mux:    asynq.NewServeMux(),
		logger: logger,
	}
}

func (w *Worker) HandleFunc(pattern string, handler func(context.Context, *asynq.Task) error) {
	w.mux.HandleFunc(pattern, handler)
}

func (w *Worker) Start() error {
	if err := w.server.Start(w.mux); err != nil {
		return fmt.Errorf("start worker server: %w", err)
	}
	w.logger.Info("worker server started")
	return nil
}

func (w *Worker) Stop() {
	w.server.Shutdown()
	w.logger.Info("worker server stopped")
}

// Scheduler only enqueues periodic tasks; it runs as its own single-replica
// process so that no deduplication is needed between competing schedulers.
type Scheduler struct {
	scheduler *asynq.Scheduler
	logger    *slog.Logger
}

func NewScheduler(cfg config.RedisConfig, logger *slog.Logger) *Scheduler {
	return &Scheduler{
		scheduler: asynq.NewScheduler(redisOpt(cfg), &asynq.SchedulerOpts{
			Logger:          slogAdapter{logger},
			PostEnqueueFunc: reportEnqueueFailure(logger),
		}),
		logger: logger,
	}
}

func (s *Scheduler) RegisterPeriodic(cronspec string, task *asynq.Task, opts ...asynq.Option) error {
	_, err := s.scheduler.Register(cronspec, task, opts...)
	return err
}

func (s *Scheduler) Start() error {
	if err := s.scheduler.Start(); err != nil {
		return fmt.Errorf("start scheduler: %w", err)
	}
	s.logger.Info("scheduler started")
	return nil
}

func (s *Scheduler) Stop() {
	s.scheduler.Shutdown()
	s.logger.Info("scheduler stopped")
}

// A single scheduler process owns every periodic task, so any enqueue that does
// not land is a real fault rather than a race with another replica.
func reportEnqueueFailure(logger *slog.Logger) func(*asynq.TaskInfo, error) {
	return func(_ *asynq.TaskInfo, err error) {
		if err == nil {
			return
		}
		logger.Error("scheduler could not enqueue task", slog.Any("error", err))
	}
}

// asynq records a handler's error nowhere on its own. An attempt that will be
// retried may still succeed, so only the one that gives up is an error.
func reportTaskFailure(logger *slog.Logger) func(context.Context, *asynq.Task, error) {
	return func(ctx context.Context, task *asynq.Task, err error) {
		retried, _ := asynq.GetRetryCount(ctx)
		maxRetry, _ := asynq.GetMaxRetry(ctx)
		logger.LogAttrs(ctx, taskFailureLevel(err, retried, maxRetry), "task failed",
			slog.String("event", "task_failed"),
			slog.String("task", task.Type()),
			slog.Int("retried", retried),
			slog.Int("max_retry", maxRetry),
			slog.String("error.message", err.Error()),
		)
	}
}

func taskFailureLevel(err error, retried, maxRetry int) slog.Level {
	if errors.Is(err, asynq.SkipRetry) || retried >= maxRetry {
		return slog.LevelError
	}
	return slog.LevelWarn
}

type slogAdapter struct{ l *slog.Logger }

func (s slogAdapter) Debug(args ...any) { s.l.Debug(fmt.Sprint(args...)) }
func (s slogAdapter) Info(args ...any)  { s.l.Info(fmt.Sprint(args...)) }
func (s slogAdapter) Warn(args ...any)  { s.l.Warn(fmt.Sprint(args...)) }
func (s slogAdapter) Error(args ...any) { s.reportError(args) }
func (s slogAdapter) Fatal(args ...any) { s.reportError(args) }

func (s slogAdapter) reportError(args []any) {
	s.l.Error("asynq error", slog.String("event", "asynq_error"), slog.String("error.message", fmt.Sprint(args...)))
}
