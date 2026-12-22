package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/auth/domain"
)

type RefreshCommand struct{ Token string }

type Refresh struct {
	sessions SessionStore
	users    Users
	tokens   Tokens
	now      func() time.Time
}

func NewRefresh(sessions SessionStore, users Users, tokens Tokens) *Refresh {
	return &Refresh{sessions: sessions, users: users, tokens: tokens, now: time.Now}
}

func (u *Refresh) Execute(ctx context.Context, command RefreshCommand) (TokenPair, error) {
	userID, err := u.tokens.ParseRefresh(command.Token)
	if err != nil {
		return TokenPair{}, err
	}
	var pair TokenPair
	err = u.sessions.RunSession(ctx, userID, func(tx SessionTx) error {
		stored, found, err := tx.LockRefreshToken(ctx, command.Token)
		if err != nil {
			return err
		}
		if err := domain.ValidateRefresh(stored, found, userID, u.now()); err != nil {
			if errors.Is(err, domain.ErrTokenRevoked) {
				return apperror.Unauthorized("token_revoked", "Refresh token has been revoked")
			}
			return apperror.Unauthorized("invalid_token", "Refresh token is not recognized or has expired")
		}
		user, err := u.users.GetByID(ctx, userID)
		if err != nil {
			return err
		}
		if err := tx.RevokeRefreshToken(ctx, command.Token); err != nil {
			return err
		}
		var issueErr error
		pair, issueErr = issueSession(ctx, user, tx, u.tokens)
		return issueErr
	})
	return pair, err
}
