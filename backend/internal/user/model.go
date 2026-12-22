package user

import (
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/database"
	"github.com/yourorg/goapp/internal/platform/database/gen"
	"github.com/yourorg/goapp/internal/user/userapi"
)

func fromGen(row gen.User) userapi.User {
	user := userapi.User{
		ID:             row.ID,
		DeletedAt:      database.TimePtr(row.DeletedAt),
		Email:          row.Email,
		HashedPassword: row.HashedPassword,
		Role:           authz.Role(row.Role),
		FirstName:      row.FirstName,
		LastName:       row.LastName,
		Locale:         row.Locale,
		IsActive:       row.IsActive,
		CreatedAt:      database.TimeOrZero(row.CreatedAt),
		UpdatedAt:      database.TimeOrZero(row.UpdatedAt),
	}
	if user.DeletedAt != nil {
		user.Email = ""
	}
	return user
}
