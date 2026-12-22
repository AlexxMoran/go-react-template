package authz

import (
	"context"

	"github.com/yourorg/goapp/internal/apperror"
)

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type Actor struct {
	ID    int64
	Email string
	Role  Role
}

func (a *Actor) IsAdmin() bool { return a != nil && a.Role == RoleAdmin }

func (a *Actor) Owns(ownerID int64) bool { return a != nil && a.ID == ownerID }

type ctxKey int

const actorKey ctxKey = iota

func WithActor(ctx context.Context, actor *Actor) context.Context {
	return context.WithValue(ctx, actorKey, actor)
}

func ActorFrom(ctx context.Context) (*Actor, bool) {
	actor, ok := ctx.Value(actorKey).(*Actor)
	return actor, ok && actor != nil
}

func RequireActor(ctx context.Context) (Actor, error) {
	actor, ok := ActorFrom(ctx)
	if !ok {
		return Actor{}, apperror.Unauthorized("unauthorized", "Authentication required")
	}
	return *actor, nil
}

func Authorize(allowed bool) error {
	if !allowed {
		return apperror.Forbidden("forbidden", "You do not have permission to perform this action")
	}
	return nil
}

func RequireRole(actor *Actor, role Role) error {
	if actor == nil {
		return apperror.Unauthorized("unauthorized", "Authentication required")
	}
	if actor.Role == role || actor.IsAdmin() {
		return nil
	}
	return apperror.Forbidden("forbidden", "You do not have permission to perform this action")
}
