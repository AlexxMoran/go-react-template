package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/auth/domain"
)

const (
	passwordResetTTL      = 30 * time.Minute
	passwordResetCooldown = time.Minute
)

type PasswordResetCommand struct{ Email string }

type EnqueuePasswordReset struct {
	queue  ResetRequestEnqueuer
	logger *slog.Logger
}

func NewEnqueuePasswordReset(queue ResetRequestEnqueuer, logger *slog.Logger) *EnqueuePasswordReset {
	return &EnqueuePasswordReset{queue: queue, logger: logger}
}

func (u *EnqueuePasswordReset) Execute(ctx context.Context, command PasswordResetCommand) error {
	if err := validatePasswordReset(command); err != nil {
		return err
	}
	warnOnFailure(u.logger, "enqueue password reset request", u.queue.EnqueuePasswordResetRequest(ctx, normalizeEmail(command.Email)))
	return nil
}

type PasswordResetLinkError struct{ Err error }

func (e PasswordResetLinkError) Error() string { return e.Err.Error() }
func (e PasswordResetLinkError) Unwrap() error { return e.Err }

type RequestPasswordResetCommand struct{ Email string }

type RequestPasswordReset struct {
	users    Users
	store    ResetRequestStore
	tokens   Tokens
	links    PasswordResetLinkBuilder
	notifier Notifier
	now      func() time.Time
}

func NewRequestPasswordReset(users Users, store ResetRequestStore, tokens Tokens, links PasswordResetLinkBuilder, notifier Notifier) *RequestPasswordReset {
	return &RequestPasswordReset{users: users, store: store, tokens: tokens, links: links, notifier: notifier, now: time.Now}
}

func (u *RequestPasswordReset) Execute(ctx context.Context, command RequestPasswordResetCommand) (int64, error) {
	user, err := u.users.GetByEmail(ctx, command.Email)
	if err != nil {
		if appErr, ok := apperror.As(err); ok && appErr.MessageKey == "not_found" {
			return 0, nil
		}
		return 0, err
	}
	if !user.IsActive || user.DeletedAt != nil {
		return 0, nil
	}
	var rawToken string
	err = u.store.RunResetRequest(ctx, user.ID, func(tx ResetRequestTx) error {
		recent, err := tx.HasRecentPasswordReset(ctx, u.now().Add(-passwordResetCooldown))
		if err != nil || recent {
			return err
		}
		token, err := u.tokens.NewPasswordReset()
		if err != nil {
			return err
		}
		if err := tx.InvalidatePasswordResetTokens(ctx); err != nil {
			return err
		}
		if err := tx.CreatePasswordResetToken(ctx, token, u.now().Add(passwordResetTTL)); err != nil {
			return err
		}
		rawToken = token
		return nil
	})
	if err != nil || rawToken == "" {
		return 0, err
	}
	resetURL, err := u.links.Build(rawToken)
	if err != nil {
		return 0, PasswordResetLinkError{Err: err}
	}
	if err := u.notifier.NotifyPasswordReset(ctx, user.ID, user.Email, resetURL, user.Locale); err != nil {
		return 0, err
	}
	return user.ID, nil
}

type ConfirmPasswordResetCommand struct{ Token, Password string }

type ConfirmPasswordReset struct {
	store    CredentialsStore
	hasher   PasswordHasher
	notifier Notifier
	logger   *slog.Logger
	now      func() time.Time
}

func NewConfirmPasswordReset(store CredentialsStore, hasher PasswordHasher, notifier Notifier, logger *slog.Logger) *ConfirmPasswordReset {
	return &ConfirmPasswordReset{store: store, hasher: hasher, notifier: notifier, logger: logger, now: time.Now}
}

func (u *ConfirmPasswordReset) Execute(ctx context.Context, command ConfirmPasswordResetCommand) error {
	if err := validatePasswordResetConfirmation(command); err != nil {
		return err
	}
	reset, found, err := u.store.GetPasswordResetToken(ctx, command.Token)
	if err != nil {
		return err
	}
	if err := domain.ValidateReset(reset, found, u.now()); err != nil {
		return apperror.BadRequest("invalid_or_expired_reset_token", "Password reset link is invalid or expired")
	}
	var recipient domain.Account
	err = u.store.RunCredentials(ctx, reset.UserID, func(tx CredentialsTx) error {
		if err := tx.Account().CanSignIn(); err != nil {
			return apperror.BadRequest("invalid_or_expired_reset_token", "Password reset link is invalid or expired")
		}
		used, err := tx.ConsumePasswordResetToken(ctx, reset.ID)
		if err != nil {
			return err
		}
		if !used {
			return apperror.BadRequest("invalid_or_expired_reset_token", "Password reset link is invalid or expired")
		}
		hash, err := u.hasher.Hash(command.Password)
		if err != nil {
			return err
		}
		if err := tx.UpdatePassword(ctx, hash); err != nil {
			return err
		}
		if err := tx.RevokeAllRefreshTokens(ctx); err != nil {
			return err
		}
		recipient = tx.Account()
		return nil
	})
	if err != nil {
		return err
	}
	warnOnFailure(u.logger, "notify password changed", u.notifier.NotifyPasswordChanged(ctx, reset.UserID, recipient.Email, recipient.Locale))
	return nil
}
