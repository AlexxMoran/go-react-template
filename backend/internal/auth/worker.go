package auth

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourorg/goapp/internal/auth/adapters"
	"github.com/yourorg/goapp/internal/auth/app/usecase"
)

func NewTokenPurger(pool *pgxpool.Pool) usecase.TokenPurger { return adapters.NewStore(pool) }

// NewRequestPasswordReset wires the worker's only auth use case without the
// API module, so the worker does not depend on account deletion.
func NewRequestPasswordReset(pool *pgxpool.Pool, tokens usecase.Tokens, users usecase.Users, notifier usecase.Notifier, publicURL string) *usecase.RequestPasswordReset {
	return usecase.NewRequestPasswordReset(users, adapters.NewStore(pool), tokens, passwordResetLinks{publicURL: publicURL}, notifier)
}

type Users = usecase.Users
