package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"

	"github.com/yourorg/goapp/internal/platform/jobs"
	"github.com/yourorg/goapp/internal/platform/mail"
)

const (
	taskWelcomeEmail         = "notifications:welcome_email"
	taskPasswordResetEmail   = "notifications:password_reset_email"
	taskPasswordChangedEmail = "notifications:password_changed_email"
)

type welcomePayload struct {
	UserID    int64  `json:"user_id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	Locale    string `json:"locale"`
}

type passwordResetPayload struct {
	UserID   int64  `json:"user_id"`
	Email    string `json:"email"`
	ResetURL string `json:"reset_url"`
	Locale   string `json:"locale"`
}

type passwordChangedPayload struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	Locale string `json:"locale"`
}

type Enqueuer struct {
	client *jobs.Client
}

func NewEnqueuer(client *jobs.Client) *Enqueuer {
	return &Enqueuer{client: client}
}

func (e *Enqueuer) NotifyWelcome(ctx context.Context, userID int64, email, firstName, locale string) error {
	payload, err := json.Marshal(welcomePayload{UserID: userID, Email: email, FirstName: firstName, Locale: locale})
	if err != nil {
		return err
	}
	return e.client.Enqueue(ctx, asynq.NewTask(taskWelcomeEmail, payload), asynq.MaxRetry(5))
}

func (e *Enqueuer) NotifyPasswordReset(ctx context.Context, userID int64, email, resetURL, locale string) error {
	payload, err := json.Marshal(passwordResetPayload{UserID: userID, Email: email, ResetURL: resetURL, Locale: locale})
	if err != nil {
		return err
	}
	return e.client.Enqueue(ctx, asynq.NewTask(taskPasswordResetEmail, payload), asynq.MaxRetry(5))
}

func (e *Enqueuer) NotifyPasswordChanged(ctx context.Context, userID int64, email, locale string) error {
	payload, err := json.Marshal(passwordChangedPayload{UserID: userID, Email: email, Locale: locale})
	if err != nil {
		return err
	}
	return e.client.Enqueue(ctx, asynq.NewTask(taskPasswordChangedEmail, payload), asynq.MaxRetry(5))
}

func RegisterJobHandlers(worker *jobs.Worker, mailer mail.Mailer, logger *slog.Logger) {
	worker.HandleFunc(taskWelcomeEmail, handleWelcome(mailer, logger))
	worker.HandleFunc(taskPasswordResetEmail, handlePasswordReset(mailer, logger))
	worker.HandleFunc(taskPasswordChangedEmail, handlePasswordChanged(mailer, logger))
}

func handlePasswordReset(mailer mail.Mailer, logger *slog.Logger) func(context.Context, *asynq.Task) error {
	return func(ctx context.Context, t *asynq.Task) error {
		var p passwordResetPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("%w: password reset payload unmarshal: %w", asynq.SkipRetry, err)
		}
		message, err := renderPasswordReset(p.Email, p.ResetURL, p.Locale)
		if err != nil {
			return fmt.Errorf("%w: render password reset email: %w", asynq.SkipRetry, err)
		}
		if err := mailer.Send(ctx, message); err != nil {
			return fmt.Errorf("send password reset email: %w", err)
		}
		logger.Info("password reset email sent", slog.Int64("user_id", p.UserID))
		return nil
	}
}

func handlePasswordChanged(mailer mail.Mailer, logger *slog.Logger) func(context.Context, *asynq.Task) error {
	return func(ctx context.Context, t *asynq.Task) error {
		var p passwordChangedPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("%w: password changed payload unmarshal: %w", asynq.SkipRetry, err)
		}
		message, err := renderPasswordChanged(p.Email, p.Locale)
		if err != nil {
			return fmt.Errorf("%w: render password changed email: %w", asynq.SkipRetry, err)
		}
		if err := mailer.Send(ctx, message); err != nil {
			return fmt.Errorf("send password changed email: %w", err)
		}
		logger.Info("password changed email sent", slog.Int64("user_id", p.UserID))
		return nil
	}
}

func handleWelcome(mailer mail.Mailer, logger *slog.Logger) func(context.Context, *asynq.Task) error {
	return func(ctx context.Context, t *asynq.Task) error {
		var p welcomePayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("%w: welcome payload unmarshal: %w", asynq.SkipRetry, err)
		}
		message, err := renderWelcome(p.FirstName, p.Email, p.Locale)
		if err != nil {
			return fmt.Errorf("%w: render welcome email: %w", asynq.SkipRetry, err)
		}
		if err := mailer.Send(ctx, message); err != nil {
			return fmt.Errorf("send welcome email: %w", err)
		}
		logger.Info("welcome email sent",
			slog.Int64("user_id", p.UserID),
			slog.String("email", p.Email))
		return nil
	}
}
