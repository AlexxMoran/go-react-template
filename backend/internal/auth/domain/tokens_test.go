package domain

import (
	"errors"
	"testing"
	"time"
)

func TestValidateRefresh(t *testing.T) {
	now := time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name   string
		token  RefreshToken
		found  bool
		userID int64
		want   error
	}{
		{name: "not found", want: ErrInvalidToken},
		{name: "belongs to another user", found: true, userID: 8, token: RefreshToken{UserID: 7}, want: ErrInvalidToken},
		{name: "revoked", found: true, userID: 7, token: RefreshToken{UserID: 7, Revoked: true}, want: ErrTokenRevoked},
		{name: "expired", found: true, userID: 7, token: RefreshToken{UserID: 7, ExpiresAt: now.Add(-time.Second)}, want: ErrInvalidToken},
		{name: "valid", found: true, userID: 7, token: RefreshToken{UserID: 7, ExpiresAt: now.Add(time.Minute)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateRefresh(tc.token, tc.found, tc.userID, now); !errors.Is(err, tc.want) {
				t.Fatalf("ValidateRefresh() error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestValidateReset(t *testing.T) {
	now := time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		token ResetToken
		found bool
		want  error
	}{
		{name: "not found", want: ErrInvalidResetToken},
		{name: "used", found: true, token: ResetToken{Used: true, ExpiresAt: now.Add(time.Minute)}, want: ErrInvalidResetToken},
		{name: "expired", found: true, token: ResetToken{ExpiresAt: now.Add(-time.Second)}, want: ErrInvalidResetToken},
		{name: "valid", found: true, token: ResetToken{ExpiresAt: now.Add(time.Minute)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateReset(tc.token, tc.found, now); !errors.Is(err, tc.want) {
				t.Fatalf("ValidateReset() error = %v, want %v", err, tc.want)
			}
		})
	}
}
