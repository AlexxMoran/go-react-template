package usecase

import (
	"context"
	"strings"

	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type UpdateProfileCommand struct {
	Actor               authz.Actor
	FirstName, LastName string
}
type UpdateProfile struct{ users Users }

func NewUpdateProfile(users Users) *UpdateProfile { return &UpdateProfile{users: users} }
func (u *UpdateProfile) Execute(ctx context.Context, command UpdateProfileCommand) (userapi.User, error) {
	if err := validateProfile(command); err != nil {
		return userapi.User{}, err
	}
	return u.users.UpdateProfile(ctx, command.Actor.ID, strings.TrimSpace(command.FirstName), strings.TrimSpace(command.LastName))
}

type UpdateLocaleCommand struct {
	Actor  authz.Actor
	Locale string
}
type UpdateLocale struct{ users Users }

func NewUpdateLocale(users Users) *UpdateLocale { return &UpdateLocale{users: users} }
func (u *UpdateLocale) Execute(ctx context.Context, command UpdateLocaleCommand) error {
	if err := validateLocale(command.Locale); err != nil {
		return err
	}
	return u.users.UpdateLocale(ctx, command.Actor.ID, command.Locale)
}
