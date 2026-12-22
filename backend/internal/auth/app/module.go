package app

import (
	"context"
	"log/slog"

	"github.com/yourorg/goapp/internal/auth/app/presenter"
	"github.com/yourorg/goapp/internal/auth/app/usecase"
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type Store interface {
	usecase.SessionStore
	usecase.CredentialsStore
	usecase.AccountDeletionStore
	RefreshTokenStore
}

type Dependencies struct {
	Users           usecase.Users
	Hasher          usecase.PasswordHasher
	Tokens          usecase.Tokens
	Notifier        usecase.Notifier
	ResetQueue      usecase.ResetRequestEnqueuer
	AccountDeletion usecase.AccountDeletionModules
	Logger          *slog.Logger
}

type Module struct {
	DeleteAccount        *usecase.DeleteAccount
	Register             *usecase.Register
	Login                *usecase.Login
	EnqueuePasswordReset *usecase.EnqueuePasswordReset
	ConfirmPasswordReset *usecase.ConfirmPasswordReset
	Refresh              *usecase.Refresh
	UpdateProfile        *usecase.UpdateProfile
	UpdateLocale         *usecase.UpdateLocale
	ChangePassword       *usecase.ChangePassword
	Presenter            *presenter.AuthPresenter
	store                Store
	users                usecase.Users
}

func NewModule(store Store, dependencies Dependencies) *Module {
	return &Module{
		DeleteAccount:        usecase.NewDeleteAccount(store, dependencies.Hasher, dependencies.AccountDeletion),
		Register:             usecase.NewRegister(dependencies.Users, dependencies.Hasher, dependencies.Notifier, dependencies.Logger),
		Login:                usecase.NewLogin(dependencies.Users, store, dependencies.Hasher, dependencies.Tokens),
		EnqueuePasswordReset: usecase.NewEnqueuePasswordReset(dependencies.ResetQueue, dependencies.Logger),
		ConfirmPasswordReset: usecase.NewConfirmPasswordReset(store, dependencies.Hasher, dependencies.Notifier, dependencies.Logger),
		Refresh:              usecase.NewRefresh(store, dependencies.Users, dependencies.Tokens),
		UpdateProfile:        usecase.NewUpdateProfile(dependencies.Users),
		UpdateLocale:         usecase.NewUpdateLocale(dependencies.Users),
		ChangePassword:       usecase.NewChangePassword(store, dependencies.Users, dependencies.Hasher, dependencies.Tokens, dependencies.Notifier, dependencies.Logger),
		Presenter:            presenter.NewAuthPresenter(),
		store:                store,
		users:                dependencies.Users,
	}
}

func (m *Module) Logout(ctx context.Context, token string) error {
	return Logout(ctx, m.store, token)
}

func (m *Module) GetMe(ctx context.Context, actor authz.Actor) (userapi.User, error) {
	return GetMe(ctx, m.users, actor)
}
