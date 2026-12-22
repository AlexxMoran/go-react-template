package presenter

import (
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type AuthPresenter struct{}

func NewAuthPresenter() *AuthPresenter { return &AuthPresenter{} }

func (p *AuthPresenter) PresentUser(user userapi.User) userapi.Response {
	return userapi.ToResponse(user)
}

func (p *AuthPresenter) PresentCurrentUser(actor authz.Actor, user userapi.User) userapi.Response {
	response := userapi.ToResponse(user)
	response.Permissions = userapi.Permissions(&actor, user)
	return response
}
