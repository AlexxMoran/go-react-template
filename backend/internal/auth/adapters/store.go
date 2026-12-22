package adapters

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/auth/app/usecase"
	"github.com/yourorg/goapp/internal/auth/domain"
	"github.com/yourorg/goapp/internal/platform/database"
	"github.com/yourorg/goapp/internal/platform/database/gen"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) RunSession(ctx context.Context, userID int64, fn func(usecase.SessionTx) error) error {
	tx, q, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := database.RequireActiveUser(ctx, q, userID); err != nil {
		return err
	}
	if err := fn(sessionTx{q: q, userID: userID}); err != nil {
		return err
	}
	return commit(ctx, tx)
}

func (s *Store) RunCredentials(ctx context.Context, userID int64, fn func(usecase.CredentialsTx) error) error {
	tx, q, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	user, err := q.LockUserForDeletion(ctx, userID)
	if err != nil {
		return apperror.Internal(err)
	}
	if err := fn(credentialsTx{q: q, user: user}); err != nil {
		return err
	}
	return commit(ctx, tx)
}

func (s *Store) RunResetRequest(ctx context.Context, userID int64, fn func(usecase.ResetRequestTx) error) error {
	tx, q, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := database.RequireActiveUser(ctx, q, userID); err != nil {
		if errors.Is(err, database.ErrInactiveUser) {
			return nil
		}
		return err
	}
	if err := fn(resetRequestTx{q: q, userID: userID}); err != nil {
		return err
	}
	return commit(ctx, tx)
}

func (s *Store) GetPasswordResetToken(ctx context.Context, token string) (domain.ResetToken, bool, error) {
	row, err := gen.New(s.pool).GetPasswordResetToken(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ResetToken{}, false, nil
	}
	if err != nil {
		return domain.ResetToken{}, false, apperror.Internal(err)
	}
	return domain.ResetToken{ID: row.ID, UserID: row.UserID, Used: row.UsedAt.Valid, ExpiresAt: row.ExpiresAt.Time}, true, nil
}

func (s *Store) RevokeRefreshToken(ctx context.Context, token string) error {
	if err := gen.New(s.pool).RevokeRefreshToken(ctx, hashToken(token)); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *Store) PurgeExpiredTokens(ctx context.Context) (int64, int64, error) {
	q := gen.New(s.pool)
	refresh, err := q.DeleteExpiredRefreshTokens(ctx)
	if err != nil {
		return 0, 0, apperror.Internal(err)
	}
	reset, err := q.DeleteExpiredPasswordResetTokens(ctx)
	if err != nil {
		return 0, 0, apperror.Internal(err)
	}
	return refresh, reset, nil
}

func (s *Store) begin(ctx context.Context) (pgx.Tx, *gen.Queries, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, nil, apperror.Internal(err)
	}
	return tx, gen.New(tx), nil
}

func commit(ctx context.Context, tx pgx.Tx) error {
	if err := tx.Commit(ctx); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

type sessionTx struct {
	q      *gen.Queries
	userID int64
}

func (t sessionTx) CreateRefreshToken(ctx context.Context, token string, expiresAt time.Time) error {
	_, err := t.q.CreateRefreshToken(ctx, gen.CreateRefreshTokenParams{UserID: t.userID, TokenHash: hashToken(token), ExpiresAt: database.Timestamptz(expiresAt)})
	if err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (t sessionTx) LockRefreshToken(ctx context.Context, token string) (domain.RefreshToken, bool, error) {
	row, err := t.q.GetRefreshToken(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RefreshToken{}, false, nil
	}
	if err != nil {
		return domain.RefreshToken{}, false, apperror.Internal(err)
	}
	return domain.RefreshToken{UserID: row.UserID, Revoked: row.RevokedAt.Valid, ExpiresAt: row.ExpiresAt.Time}, true, nil
}

func (t sessionTx) RevokeRefreshToken(ctx context.Context, token string) error {
	if err := t.q.RevokeRefreshToken(ctx, hashToken(token)); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

type credentialsTx struct {
	q    *gen.Queries
	user gen.User
}

func (t credentialsTx) Account() domain.Account {
	var deletedAt *time.Time
	if t.user.DeletedAt.Valid {
		value := t.user.DeletedAt.Time
		deletedAt = &value
	}
	return domain.Account{ID: t.user.ID, Email: t.user.Email, Locale: t.user.Locale, IsActive: t.user.IsActive, DeletedAt: deletedAt, HashedPassword: t.user.HashedPassword}
}

func (t credentialsTx) UpdatePassword(ctx context.Context, hash string) error {
	if err := t.q.UpdateUserPassword(ctx, gen.UpdateUserPasswordParams{ID: t.user.ID, HashedPassword: hash}); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (t credentialsTx) RevokeAllRefreshTokens(ctx context.Context) error {
	if err := t.q.RevokeAllUserRefreshTokens(ctx, t.user.ID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (t credentialsTx) CreateRefreshToken(ctx context.Context, token string, expiresAt time.Time) error {
	_, err := t.q.CreateRefreshToken(ctx, gen.CreateRefreshTokenParams{UserID: t.user.ID, TokenHash: hashToken(token), ExpiresAt: database.Timestamptz(expiresAt)})
	if err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (t credentialsTx) ConsumePasswordResetToken(ctx context.Context, tokenID int64) (bool, error) {
	count, err := t.q.UsePasswordResetToken(ctx, tokenID)
	if err != nil {
		return false, apperror.Internal(err)
	}
	return count > 0, nil
}

type resetRequestTx struct {
	q      *gen.Queries
	userID int64
}

func (t resetRequestTx) HasRecentPasswordReset(ctx context.Context, since time.Time) (bool, error) {
	recent, err := t.q.HasRecentActivePasswordResetToken(ctx, gen.HasRecentActivePasswordResetTokenParams{UserID: t.userID, CreatedAt: database.Timestamptz(since)})
	if err != nil {
		return false, apperror.Internal(err)
	}
	return recent, nil
}

func (t resetRequestTx) InvalidatePasswordResetTokens(ctx context.Context) error {
	if err := t.q.InvalidateUserPasswordResetTokens(ctx, t.userID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (t resetRequestTx) CreatePasswordResetToken(ctx context.Context, token string, expiresAt time.Time) error {
	_, err := t.q.CreatePasswordResetToken(ctx, gen.CreatePasswordResetTokenParams{UserID: t.userID, TokenHash: hashToken(token), ExpiresAt: database.Timestamptz(expiresAt)})
	if err != nil {
		return apperror.Internal(err)
	}
	return nil
}
