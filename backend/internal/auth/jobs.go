package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"

	"github.com/yourorg/goapp/internal/auth/app/usecase"
	"github.com/yourorg/goapp/internal/platform/jobs"
)

const (
	taskPurgeTokens          = "auth:purge_refresh_tokens"
	taskPasswordResetRequest = "auth:password_reset_request"
)
const purgeTokensSchedule = "0 * * * *"

type passwordResetRequestPayload struct {
	Email string `json:"email"`
}
type JobEnqueuer struct{ client *jobs.Client }

func NewJobEnqueuer(client *jobs.Client) *JobEnqueuer { return &JobEnqueuer{client: client} }
func (e *JobEnqueuer) EnqueuePasswordResetRequest(ctx context.Context, email string) error {
	payload, err := json.Marshal(passwordResetRequestPayload{Email: email})
	if err != nil {
		return err
	}
	return e.client.Enqueue(ctx, asynq.NewTask(taskPasswordResetRequest, payload), asynq.MaxRetry(3))
}

func RegisterJobHandlers(worker *jobs.Worker, requestPasswordReset *usecase.RequestPasswordReset, purger usecase.TokenPurger, logger *slog.Logger) {
	worker.HandleFunc(taskPurgeTokens, handlePurgeTokens(purger, logger))
	worker.HandleFunc(taskPasswordResetRequest, handlePasswordResetRequest(requestPasswordReset, logger))
}

func RegisterPeriodicJobs(scheduler *jobs.Scheduler) error {
	return scheduler.RegisterPeriodic(purgeTokensSchedule, asynq.NewTask(taskPurgeTokens, nil))
}

func handlePasswordResetRequest(requestPasswordReset *usecase.RequestPasswordReset, logger *slog.Logger) func(context.Context, *asynq.Task) error {
	return func(ctx context.Context, t *asynq.Task) error {
		var p passwordResetRequestPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("%w: password reset request payload unmarshal: %w", asynq.SkipRetry, err)
		}
		userID, err := requestPasswordReset.Execute(ctx, usecase.RequestPasswordResetCommand{Email: p.Email})
		if err != nil {
			var linkErr usecase.PasswordResetLinkError
			if errors.As(err, &linkErr) {
				return fmt.Errorf("%w: build password reset url: %w", asynq.SkipRetry, err)
			}
			return fmt.Errorf("process password reset request: %w", err)
		}
		if userID != 0 {
			logger.Info("password reset requested", slog.Int64("user_id", userID))
		}
		return nil
	}
}

func handlePurgeTokens(purger usecase.TokenPurger, logger *slog.Logger) func(context.Context, *asynq.Task) error {
	return func(ctx context.Context, _ *asynq.Task) error {
		refresh, reset, err := purger.PurgeExpiredTokens(ctx)
		if err != nil {
			return fmt.Errorf("purge auth tokens: %w", err)
		}
		logger.Info("purged credential tokens", slog.Int64("refresh_deleted", refresh), slog.Int64("password_reset_deleted", reset))
		return nil
	}
}
