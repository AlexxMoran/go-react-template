package presenter

import (
	"testing"

	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/user/userapi"
)

func TestAuthPresenter_PresentUser_MapsWithoutPermissions(t *testing.T) {
	response := NewAuthPresenter().PresentUser(userapi.User{ID: 7, Email: "ada@example.com"})
	if response.ID != 7 || response.Permissions != nil {
		t.Fatalf("response = %+v, want the mapped user without permissions", response)
	}
}

func TestAuthPresenter_PresentCurrentUser_AttachesOwnPermissions(t *testing.T) {
	actor := authz.Actor{ID: 7, Role: authz.RoleUser}
	response := NewAuthPresenter().PresentCurrentUser(actor, userapi.User{ID: 7, Email: "ada@example.com"})
	if !response.Permissions["edit"] {
		t.Fatalf("response = %+v, want the actor to manage their own record", response)
	}
}
