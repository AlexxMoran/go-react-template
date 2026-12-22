package usecase

import (
	"context"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/auth/domain"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type LoginCommand struct{ Email, Password string }

type Login struct {
	users    Users
	sessions SessionStore
	hasher   PasswordHasher
	tokens   Tokens
}

func NewLogin(users Users, sessions SessionStore, hasher PasswordHasher, tokens Tokens) *Login {
	return &Login{users: users, sessions: sessions, hasher: hasher, tokens: tokens}
}

func (u *Login) Execute(ctx context.Context, command LoginCommand) (TokenPair, error) {
	if err := validateLogin(command); err != nil {
		return TokenPair{}, err
	}
	user, err := u.users.GetByEmail(ctx, normalizeEmail(command.Email))
	if err != nil || !u.hasher.Check(user.HashedPassword, command.Password) {
		return TokenPair{}, apperror.Unauthorized("invalid_credentials", "Incorrect email or password")
	}
	if err := canSignIn(user); err != nil {
		return TokenPair{}, err
	}
	var pair TokenPair
	err = u.sessions.RunSession(ctx, user.ID, func(tx SessionTx) error {
		var issueErr error
		pair, issueErr = issueSession(ctx, user, tx, u.tokens)
		return issueErr
	})
	return pair, err
}

func canSignIn(user userapi.User) error {
	account := domain.Account{ID: user.ID, Email: user.Email, IsActive: user.IsActive, DeletedAt: user.DeletedAt, HashedPassword: user.HashedPassword}
	if err := account.CanSignIn(); err != nil {
		return apperror.Forbidden("inactive_user", "Account is inactive")
	}
	return nil
}
