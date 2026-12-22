package database

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/platform/database/gen"
)

// Tx is a transaction opened by one module and joined by adapters of other
// modules when a scenario's writes span modules and must commit together.
type Tx struct{ tx pgx.Tx }

func NewTx(tx pgx.Tx) Tx { return Tx{tx: tx} }

func (t Tx) Queries() *gen.Queries { return gen.New(t.tx) }

// ErrInactiveUser lets callers recognize RequireActiveUser's refusal with errors.Is.
var ErrInactiveUser = errors.New("inactive user")

// RequireActiveUser takes a shared lock on the user row, so a write that
// creates data for the user either finishes before an account deletion starts
// or waits for it and is rejected.
func RequireActiveUser(ctx context.Context, q *gen.Queries, userID int64) error {
	_, err := q.ShareActiveUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.Wrap(ErrInactiveUser, http.StatusForbidden, "inactive_user", "Account is inactive")
	}
	if err != nil {
		return apperror.Internal(err)
	}
	return nil
}
