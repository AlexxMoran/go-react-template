package app

import "context"

type RefreshTokenStore interface {
	RevokeRefreshToken(ctx context.Context, token string) error
}

func Logout(ctx context.Context, store RefreshTokenStore, token string) error {
	if token == "" {
		return nil
	}
	return store.RevokeRefreshToken(ctx, token)
}
