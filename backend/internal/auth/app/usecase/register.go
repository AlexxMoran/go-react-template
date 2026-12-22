package usecase

import (
	"context"
	"log/slog"
	"strings"

	"github.com/yourorg/goapp/internal/user/userapi"
)

type RegisterCommand struct {
	Email, Password, FirstName, LastName, Locale string
}
type Register struct {
	users    Users
	hasher   PasswordHasher
	notifier Notifier
	logger   *slog.Logger
}

func NewRegister(users Users, hasher PasswordHasher, notifier Notifier, logger *slog.Logger) *Register {
	return &Register{users: users, hasher: hasher, notifier: notifier, logger: logger}
}

func (u *Register) Execute(ctx context.Context, command RegisterCommand) (userapi.User, error) {
	if err := validateRegister(command); err != nil {
		return userapi.User{}, err
	}
	hash, err := u.hasher.Hash(command.Password)
	if err != nil {
		return userapi.User{}, err
	}
	user, err := u.users.Create(ctx, userapi.CreateParams{Email: normalizeEmail(command.Email), HashedPassword: hash, FirstName: strings.TrimSpace(command.FirstName), LastName: strings.TrimSpace(command.LastName), Locale: registrationLocale(command.Locale)})
	if err != nil {
		return userapi.User{}, err
	}
	warnOnFailure(u.logger, "notify welcome", u.notifier.NotifyWelcome(ctx, user.ID, user.Email, user.FirstName, user.Locale))
	return user, nil
}
