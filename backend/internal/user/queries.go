package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/platform/database/gen"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type queries struct {
	q *gen.Queries
}

func newQueries(db gen.DBTX) *queries {
	return &queries{q: gen.New(db)}
}

func (r *queries) GetByID(ctx context.Context, id int64) (userapi.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userapi.User{}, apperror.NotFound("not_found", "User not found")
		}
		return userapi.User{}, apperror.Internal(err)
	}
	return fromGen(row), nil
}

func (r *queries) IsActive(ctx context.Context, id int64) (bool, error) {
	active, err := r.q.IsUserActive(ctx, id)
	if err != nil {
		return false, apperror.Internal(err)
	}
	return active, nil
}

func (r *queries) GetByEmail(ctx context.Context, email string) (userapi.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userapi.User{}, apperror.NotFound("not_found", "User not found")
		}
		return userapi.User{}, apperror.Internal(err)
	}
	return fromGen(row), nil
}

func (r *queries) ByIDs(ctx context.Context, ids []int64) (map[int64]userapi.User, error) {
	if len(ids) == 0 {
		return map[int64]userapi.User{}, nil
	}
	rows, err := r.q.GetUsersByIDs(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	users := make(map[int64]userapi.User, len(rows))
	for _, row := range rows {
		users[row.ID] = fromGen(row)
	}
	return users, nil
}
