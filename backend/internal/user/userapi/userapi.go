package userapi

import (
	"time"

	"github.com/yourorg/goapp/internal/authz"
)

type User struct {
	DeletedAt      *time.Time
	ID             int64
	Email          string
	HashedPassword string
	Role           authz.Role
	FirstName      string
	LastName       string
	Locale         string
	IsActive       bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type CreateParams struct {
	Email          string
	HashedPassword string
	Role           authz.Role
	FirstName      string
	LastName       string
	Locale         string
}

type Response struct {
	ID          int64           `json:"id"`
	Email       string          `json:"email"`
	Role        string          `json:"role"`
	FirstName   string          `json:"first_name"`
	LastName    string          `json:"last_name"`
	Locale      string          `json:"locale"`
	IsActive    bool            `json:"is_active"`
	CreatedAt   time.Time       `json:"created_at"`
	Permissions map[string]bool `json:"permissions,omitempty"`
}

func ToResponse(u User) Response {
	return Response{
		ID:        u.ID,
		Email:     u.Email,
		Role:      string(u.Role),
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Locale:    u.Locale,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
	}
}

func Permissions(actor *authz.Actor, u User) map[string]bool {
	canManage := actor != nil && (actor.IsAdmin() || actor.Owns(u.ID))
	return map[string]bool{
		"view": canManage,
		"edit": canManage,
	}
}
