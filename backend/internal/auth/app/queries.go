package app

import (
	"context"

	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type UserReader interface {
	GetByID(context.Context, int64) (userapi.User, error)
}

func GetMe(ctx context.Context, users UserReader, actor authz.Actor) (userapi.User, error) {
	return users.GetByID(ctx, actor.ID)
}
