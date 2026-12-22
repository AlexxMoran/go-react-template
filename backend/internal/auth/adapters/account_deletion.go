package adapters

import (
	"context"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/auth/app/usecase"
	"github.com/yourorg/goapp/internal/platform/database"
	"github.com/yourorg/goapp/internal/platform/database/gen"
)

// RunAccountDeletion locks the account before related rows and commits all cleanup together.
func (s *Store) RunAccountDeletion(ctx context.Context, userID int64, fn func(database.Tx, usecase.DeletingAccount) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return apperror.Internal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := gen.New(tx)
	user, err := q.LockUserForDeletion(ctx, userID)
	if err != nil {
		return apperror.Internal(err)
	}
	if err := fn(database.NewTx(tx), deletingAccount{q: q, user: user}); err != nil {
		return err
	}
	return commit(ctx, tx)
}

type deletingAccount struct {
	q    *gen.Queries
	user gen.User
}

func (a deletingAccount) Deleted() bool          { return a.user.DeletedAt.Valid }
func (a deletingAccount) HashedPassword() string { return a.user.HashedPassword }
func (a deletingAccount) EraseIdentity(ctx context.Context) error {
	if err := a.q.RevokeAllUserRefreshTokens(ctx, a.user.ID); err != nil {
		return apperror.Internal(err)
	}
	if err := a.q.DeleteUserPasswordResetTokens(ctx, a.user.ID); err != nil {
		return apperror.Internal(err)
	}
	if err := a.q.AnonymizeUser(ctx, a.user.ID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}
