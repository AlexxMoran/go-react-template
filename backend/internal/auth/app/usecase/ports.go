package usecase

import (
	"context"
	"time"

	"github.com/yourorg/goapp/internal/auth/domain"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type TokenPair struct {
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}

type Users interface {
	Create(ctx context.Context, params userapi.CreateParams) (userapi.User, error)
	UpdateProfile(ctx context.Context, id int64, firstName, lastName string) (userapi.User, error)
	UpdateLocale(ctx context.Context, id int64, locale string) error
	GetByID(ctx context.Context, id int64) (userapi.User, error)
	GetByEmail(ctx context.Context, email string) (userapi.User, error)
}

type Notifier interface {
	NotifyWelcome(ctx context.Context, userID int64, email, firstName, locale string) error
	NotifyPasswordReset(ctx context.Context, userID int64, email, resetURL, locale string) error
	NotifyPasswordChanged(ctx context.Context, userID int64, email, locale string) error
}

type ResetRequestEnqueuer interface {
	EnqueuePasswordResetRequest(ctx context.Context, email string) error
}

type PasswordHasher interface {
	Hash(plaintext string) (string, error)
	Check(hash, plaintext string) bool
}

type Tokens interface {
	GenerateAccess(user userapi.User) (string, error)
	GenerateRefresh(userID int64) (string, time.Time, error)
	ParseRefresh(token string) (int64, error)
	NewPasswordReset() (string, error)
}

type SessionTx interface {
	CreateRefreshToken(ctx context.Context, token string, expiresAt time.Time) error
	LockRefreshToken(ctx context.Context, token string) (domain.RefreshToken, bool, error)
	RevokeRefreshToken(ctx context.Context, token string) error
}

type SessionStore interface {
	RunSession(ctx context.Context, userID int64, fn func(SessionTx) error) error
}

type CredentialsTx interface {
	Account() domain.Account
	UpdatePassword(ctx context.Context, hash string) error
	RevokeAllRefreshTokens(ctx context.Context) error
	CreateRefreshToken(ctx context.Context, token string, expiresAt time.Time) error
	ConsumePasswordResetToken(ctx context.Context, tokenID int64) (bool, error)
}

type CredentialsStore interface {
	RunCredentials(ctx context.Context, userID int64, fn func(CredentialsTx) error) error
	GetPasswordResetToken(ctx context.Context, token string) (domain.ResetToken, bool, error)
}

type ResetRequestTx interface {
	HasRecentPasswordReset(ctx context.Context, since time.Time) (bool, error)
	InvalidatePasswordResetTokens(ctx context.Context) error
	CreatePasswordResetToken(ctx context.Context, token string, expiresAt time.Time) error
}

type ResetRequestStore interface {
	RunResetRequest(ctx context.Context, userID int64, fn func(ResetRequestTx) error) error
}

type TokenPurger interface {
	PurgeExpiredTokens(ctx context.Context) (refreshDeleted, resetDeleted int64, err error)
}

type PasswordResetLinkBuilder interface {
	Build(token string) (string, error)
}
