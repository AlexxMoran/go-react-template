package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/database"
	"github.com/yourorg/goapp/internal/platform/database/gen"
	"github.com/yourorg/goapp/internal/user/userapi"
)

const defaultLocale = "en"

type repository struct {
	q *gen.Queries
}

func newRepository(db gen.DBTX) *repository {
	return &repository{q: gen.New(db)}
}

func (r *repository) Create(ctx context.Context, p userapi.CreateParams) (userapi.User, error) {
	role := p.Role
	if role == "" {
		role = authz.RoleUser
	}
	locale := p.Locale
	if locale == "" {
		locale = defaultLocale
	}
	row, err := r.q.CreateUser(ctx, gen.CreateUserParams{
		Email:          p.Email,
		HashedPassword: p.HashedPassword,
		Role:           string(role),
		FirstName:      p.FirstName,
		LastName:       p.LastName,
		Locale:         locale,
	})
	if err != nil {
		if _, ok := database.UniqueViolationConstraint(err); ok {
			return userapi.User{}, apperror.Conflict("email_taken", "Email is already registered")
		}
		return userapi.User{}, apperror.Internal(err)
	}
	return fromGen(row), nil
}

func (r *repository) UpdateProfile(ctx context.Context, id int64, firstName, lastName string) (userapi.User, error) {
	row, err := r.q.UpdateUserProfile(ctx, gen.UpdateUserProfileParams{
		ID:        id,
		FirstName: firstName,
		LastName:  lastName,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return userapi.User{}, apperror.Forbidden("inactive_user", "Account is inactive")
	}
	if err != nil {
		return userapi.User{}, apperror.Internal(err)
	}
	return fromGen(row), nil
}

func (r *repository) UpdateLocale(ctx context.Context, id int64, locale string) error {
	updated, err := r.q.UpdateUserLocale(ctx, gen.UpdateUserLocaleParams{ID: id, Locale: locale})
	if err != nil {
		return apperror.Internal(err)
	}
	if updated == 0 {
		return apperror.Forbidden("inactive_user", "Account is inactive")
	}
	return nil
}
