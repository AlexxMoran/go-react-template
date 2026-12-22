package domain

import (
	"errors"
	"time"
)

var (
	ErrInvalidToken      = errors.New("invalid token")
	ErrTokenRevoked      = errors.New("token revoked")
	ErrInvalidResetToken = errors.New("invalid or expired reset token")
)

type RefreshToken struct {
	UserID    int64
	Revoked   bool
	ExpiresAt time.Time
}

type ResetToken struct {
	ID        int64
	UserID    int64
	Used      bool
	ExpiresAt time.Time
}

func ValidateRefresh(token RefreshToken, found bool, userID int64, now time.Time) error {
	if !found || token.UserID != userID {
		return ErrInvalidToken
	}
	if token.Revoked {
		return ErrTokenRevoked
	}
	if !token.ExpiresAt.IsZero() && now.After(token.ExpiresAt) {
		return ErrInvalidToken
	}
	return nil
}

func ValidateReset(token ResetToken, found bool, now time.Time) error {
	if !found || token.Used || now.After(token.ExpiresAt) {
		return ErrInvalidResetToken
	}
	return nil
}
