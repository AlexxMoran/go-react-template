package usecase

import (
	"context"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/database"
)

type DeletingAccount interface {
	Deleted() bool
	HashedPassword() string
	EraseIdentity(context.Context) error
}
type AccountDeletionStore interface {
	RunAccountDeletion(context.Context, int64, func(database.Tx, DeletingAccount) error) error
}

// AccountDeletionModules lists the modules that act when an account is deleted:
// one field per module, each called inside the deletion transaction. It is
// empty until a module that owns user data joins it (see docs/EXTENDING.md).
type AccountDeletionModules struct{}

type DeleteAccount struct {
	store   AccountDeletionStore
	hasher  PasswordHasher
	modules AccountDeletionModules
}

type DeleteAccountCommand struct {
	Actor    authz.Actor
	Password string
}

func NewDeleteAccount(store AccountDeletionStore, hasher PasswordHasher, modules AccountDeletionModules) *DeleteAccount {
	return &DeleteAccount{store: store, hasher: hasher, modules: modules}
}

func (u *DeleteAccount) Execute(ctx context.Context, command DeleteAccountCommand) error {
	userID := command.Actor.ID
	err := u.store.RunAccountDeletion(ctx, userID, func(tx database.Tx, account DeletingAccount) error {
		if account.Deleted() {
			return nil
		}
		if !u.hasher.Check(account.HashedPassword(), command.Password) {
			return apperror.Unauthorized("invalid_credentials", "Current password is incorrect")
		}
		return account.EraseIdentity(ctx)
	})
	return err
}
