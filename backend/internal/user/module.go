package user

import (
	"context"

	"github.com/yourorg/goapp/internal/platform/database/gen"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type Module struct {
	repo    *repository
	queries *queries
}

func New(db gen.DBTX) *Module {
	return &Module{
		repo:    newRepository(db),
		queries: newQueries(db),
	}
}

func (m *Module) Create(ctx context.Context, p userapi.CreateParams) (userapi.User, error) {
	return m.repo.Create(ctx, p)
}

func (m *Module) UpdateProfile(ctx context.Context, id int64, firstName, lastName string) (userapi.User, error) {
	return m.repo.UpdateProfile(ctx, id, firstName, lastName)
}

func (m *Module) UpdateLocale(ctx context.Context, id int64, locale string) error {
	return m.repo.UpdateLocale(ctx, id, locale)
}

func (m *Module) GetByID(ctx context.Context, id int64) (userapi.User, error) {
	return m.queries.GetByID(ctx, id)
}

func (m *Module) IsActive(ctx context.Context, id int64) (bool, error) {
	return m.queries.IsActive(ctx, id)
}

func (m *Module) GetByEmail(ctx context.Context, email string) (userapi.User, error) {
	return m.queries.GetByEmail(ctx, email)
}

func (m *Module) ByIDs(ctx context.Context, ids []int64) (map[int64]userapi.User, error) {
	return m.queries.ByIDs(ctx, ids)
}
