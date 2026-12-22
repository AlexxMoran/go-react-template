package usecase

import (
	"context"
	"log/slog"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/authz"
)

type ChangePasswordCommand struct {
	Actor                        authz.Actor
	CurrentPassword, NewPassword string
}
type ChangePassword struct {
	store    CredentialsStore
	users    Users
	hasher   PasswordHasher
	tokens   Tokens
	notifier Notifier
	logger   *slog.Logger
}

func NewChangePassword(store CredentialsStore, users Users, hasher PasswordHasher, tokens Tokens, notifier Notifier, logger *slog.Logger) *ChangePassword {
	return &ChangePassword{store: store, users: users, hasher: hasher, tokens: tokens, notifier: notifier, logger: logger}
}

func (u *ChangePassword) Execute(ctx context.Context, command ChangePasswordCommand) (TokenPair, error) {
	if err := validatePasswordChange(command); err != nil {
		return TokenPair{}, err
	}
	user, err := u.users.GetByID(ctx, command.Actor.ID)
	if err != nil {
		return TokenPair{}, err
	}
	var pair TokenPair
	err = u.store.RunCredentials(ctx, command.Actor.ID, func(tx CredentialsTx) error {
		account := tx.Account()
		if err := account.CanSignIn(); err != nil || !u.hasher.Check(account.HashedPassword, command.CurrentPassword) {
			return apperror.Unauthorized("invalid_credentials", "Current password is incorrect")
		}
		hash, err := u.hasher.Hash(command.NewPassword)
		if err != nil {
			return err
		}
		if err := tx.UpdatePassword(ctx, hash); err != nil {
			return err
		}
		if err := tx.RevokeAllRefreshTokens(ctx); err != nil {
			return err
		}
		var issueErr error
		pair, issueErr = issueSession(ctx, user, tx, u.tokens)
		return issueErr
	})
	if err != nil {
		return TokenPair{}, err
	}
	warnOnFailure(u.logger, "notify password changed", u.notifier.NotifyPasswordChanged(ctx, user.ID, user.Email, user.Locale))
	return pair, nil
}
