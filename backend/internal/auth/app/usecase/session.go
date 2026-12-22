package usecase

import (
	"context"
	"time"

	"github.com/yourorg/goapp/internal/user/userapi"
)

func issueSession(ctx context.Context, user userapi.User, tx interface {
	CreateRefreshToken(context.Context, string, time.Time) error
}, tokens Tokens,
) (TokenPair, error) {
	access, err := tokens.GenerateAccess(user)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, expiresAt, err := tokens.GenerateRefresh(user.ID)
	if err != nil {
		return TokenPair{}, err
	}
	if err := tx.CreateRefreshToken(ctx, refresh, expiresAt); err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh, RefreshExpiresAt: expiresAt}, nil
}
