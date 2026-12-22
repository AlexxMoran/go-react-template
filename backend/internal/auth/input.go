package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/goapp/internal/apperror"
	"github.com/yourorg/goapp/internal/auth/app/usecase"
	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/httpx"
)

func decodeRegisterCommand(c *gin.Context) (usecase.RegisterCommand, error) {
	request, err := httpx.Decode[RegisterRequest](c)
	if err != nil {
		return usecase.RegisterCommand{}, err
	}
	return usecase.RegisterCommand{
		Email: request.Email, Password: request.Password, FirstName: request.FirstName, LastName: request.LastName,
		Locale: request.Locale,
	}, nil
}

func decodeLoginCommand(c *gin.Context) (usecase.LoginCommand, error) {
	request, err := httpx.Decode[LoginRequest](c)
	if err != nil {
		return usecase.LoginCommand{}, err
	}
	return usecase.LoginCommand{Email: request.Email, Password: request.Password}, nil
}

func decodePasswordResetCommand(c *gin.Context) (usecase.PasswordResetCommand, error) {
	request, err := httpx.Decode[PasswordResetRequest](c)
	if err != nil {
		return usecase.PasswordResetCommand{}, err
	}
	return usecase.PasswordResetCommand{Email: request.Email}, nil
}

func decodeConfirmPasswordResetCommand(c *gin.Context) (usecase.ConfirmPasswordResetCommand, error) {
	request, err := httpx.Decode[PasswordResetConfirmRequest](c)
	if err != nil {
		return usecase.ConfirmPasswordResetCommand{}, err
	}
	return usecase.ConfirmPasswordResetCommand{Token: request.Token, Password: request.Password}, nil
}

func decodeActor(c *gin.Context) (authz.Actor, error) { return authz.RequireActor(c.Request.Context()) }

func decodeRefreshCommand(c *gin.Context) (usecase.RefreshCommand, error) {
	token, err := c.Cookie(refreshCookieName)
	if err != nil || token == "" {
		return usecase.RefreshCommand{}, apperror.Unauthorized("missing_token", "Refresh token is missing")
	}
	return usecase.RefreshCommand{Token: token}, nil
}

func decodeLogoutCommand(c *gin.Context) string {
	token, _ := c.Cookie(refreshCookieName)
	return token
}

type actorCommand struct{ Actor authz.Actor }

func decodeGetMeCommand(c *gin.Context) (actorCommand, error) {
	actor, err := decodeActor(c)
	if err != nil {
		return actorCommand{}, err
	}
	return actorCommand{Actor: actor}, nil
}

func decodeUpdateProfileCommand(c *gin.Context) (usecase.UpdateProfileCommand, error) {
	actor, err := decodeActor(c)
	if err != nil {
		return usecase.UpdateProfileCommand{}, err
	}
	request, err := httpx.Decode[UpdateProfileRequest](c)
	if err != nil {
		return usecase.UpdateProfileCommand{}, err
	}
	return usecase.UpdateProfileCommand{Actor: actor, FirstName: request.FirstName, LastName: request.LastName}, nil
}

func decodeUpdateLocaleCommand(c *gin.Context) (usecase.UpdateLocaleCommand, error) {
	actor, err := decodeActor(c)
	if err != nil {
		return usecase.UpdateLocaleCommand{}, err
	}
	request, err := httpx.Decode[UpdateLocaleRequest](c)
	if err != nil {
		return usecase.UpdateLocaleCommand{}, err
	}
	return usecase.UpdateLocaleCommand{Actor: actor, Locale: request.Locale}, nil
}

func decodeChangePasswordCommand(c *gin.Context) (usecase.ChangePasswordCommand, error) {
	actor, err := decodeActor(c)
	if err != nil {
		return usecase.ChangePasswordCommand{}, err
	}
	request, err := httpx.Decode[ChangePasswordRequest](c)
	if err != nil {
		return usecase.ChangePasswordCommand{}, err
	}
	return usecase.ChangePasswordCommand{Actor: actor, CurrentPassword: request.CurrentPassword, NewPassword: request.NewPassword}, nil
}
